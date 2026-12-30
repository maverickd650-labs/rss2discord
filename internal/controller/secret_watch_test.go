/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/config"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	"github.com/maverickd650-labs/rss2discord/api/v1beta1"
)

// testSecretName names the Secret in the tests that don't need a real one.
const testSecretName = "webhook-url"

// sendBackedOff and fetchBackedOff are feeds in permanent backoff after a
// send failure (fetch still Reachable) and after a fetch failure.
func sendBackedOff(url string) v1beta1.FeedStatus {
	return v1beta1.FeedStatus{
		Name: testFeedName(url), URL: url, BackoffUntil: metav1TimeRFC3339("2026-01-01T18:00:00Z"), RetryCount: 3,
		Conditions: []metav1.Condition{{Type: v1beta1.FeedConditionTypeReachable, Status: metav1.ConditionTrue}},
	}
}

func fetchBackedOff(url string) v1beta1.FeedStatus {
	return v1beta1.FeedStatus{
		Name: testFeedName(url), URL: url, BackoffUntil: metav1TimeRFC3339("2026-01-01T18:00:00Z"), RetryCount: 3,
		Conditions: []metav1.Condition{{Type: v1beta1.FeedConditionTypeReachable, Status: metav1.ConditionFalse}},
	}
}

func TestNoteWebhookSecretVersion(t *testing.T) {
	tests := []struct {
		name        string
		recorded    string
		observed    string
		wantCleared bool
	}{
		{"first observation clears send backoffs (Secret may have changed before the upgrade)", "", "100", true},
		{"unchanged Secret keeps backoffs", "100", "100", false},
		{"changed Secret clears send backoffs", "100", "101", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fg := &v1beta1.FeedGroup{Status: v1beta1.FeedGroupStatus{
				WebhookSecretResourceVersion: tc.recorded,
				Feeds:                        []v1beta1.FeedStatus{sendBackedOff("send"), fetchBackedOff("fetch")},
			}}
			noteWebhookSecretVersion(fg, tc.observed)

			if got := fg.Status.WebhookSecretResourceVersion; got != tc.observed {
				t.Errorf("recorded version = %q, want %q", got, tc.observed)
			}
			send, fetch := fg.Status.Feeds[0], fg.Status.Feeds[1]
			if cleared := send.BackoffUntil == nil && send.RetryCount == 0; cleared != tc.wantCleared {
				t.Errorf("send backoff cleared = %v, want %v (%+v)", cleared, tc.wantCleared, send)
			}
			if fetch.BackoffUntil == nil || fetch.RetryCount != 3 {
				t.Errorf("a fetch-failure backoff must survive a Secret change: %+v", fetch)
			}
		})
	}
}

func TestStripMetadataOnlyAnnotations(t *testing.T) {
	transform := StripMetadataOnlyAnnotations()

	meta := &metav1.PartialObjectMetadata{ObjectMeta: metav1.ObjectMeta{
		Name:          testSecretName,
		Labels:        map[string]string{"app": "x"},
		Annotations:   map[string]string{"kubectl.kubernetes.io/last-applied-configuration": `{"data":{"url":"c2VjcmV0"}}`},
		ManagedFields: []metav1.ManagedFieldsEntry{{Manager: "kubectl"}},
	}}
	if _, err := transform(meta); err != nil {
		t.Fatal(err)
	}
	if meta.Annotations != nil || meta.ManagedFields != nil {
		t.Errorf("metadata-only object kept annotations/managedFields: %+v", meta.ObjectMeta)
	}
	if meta.Name != testSecretName || meta.Labels["app"] != "x" {
		t.Errorf("name/labels must survive: %+v", meta.ObjectMeta)
	}

	full := &v1beta1.FeedGroup{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{"keep": "me"}}}
	if _, err := transform(full); err != nil {
		t.Fatal(err)
	}
	if full.Annotations["keep"] != "me" {
		t.Error("typed objects must be left untouched")
	}
}

// TestFeedGroupsForSecretListFailure pins that a failed FeedGroup List maps
// the Secret event to nothing rather than panicking: the dropped wake-up is
// made up by the FeedGroup's normal RequeueAfter.
func TestFeedGroupsForSecretListFailure(t *testing.T) {
	failing := interceptor.NewClient(fake.NewClientBuilder().Build(), interceptor.Funcs{
		List: func(context.Context, client.WithWatch, client.ObjectList, ...client.ListOption) error {
			return errors.New("cache not synced")
		},
	})
	r := &FeedGroupReconciler{Client: failing}
	secret := &metav1.PartialObjectMetadata{ObjectMeta: metav1.ObjectMeta{Name: testSecretName, Namespace: testNamespace}}
	if got := r.feedGroupsForSecret(t.Context(), secret); got != nil {
		t.Errorf("requests = %v, want none when listing FeedGroups fails", got)
	}
}

// TestFeedGroupsForSecretMapsByNamespaceAndName pins which FeedGroups a Secret
// event enqueues: those in the Secret's namespace that reference it by name,
// and nothing else (not same-named Secrets elsewhere, not other Secrets).
func TestFeedGroupsForSecretMapsByNamespaceAndName(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := v1beta1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	group := func(namespace, name, secret string) *v1beta1.FeedGroup {
		fg := &v1beta1.FeedGroup{ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name}}
		fg.Spec.DiscordWebhookSecretRef.Name = secret
		return fg
	}
	c := fake.NewClientBuilder().WithScheme(scheme).
		WithIndex(&v1beta1.FeedGroup{}, webhookSecretNameField, indexWebhookSecretName).
		WithObjects(
			group("ns-a", "references-1", "watched"),
			group("ns-a", "references-2", "watched"),
			group("ns-a", "other-secret", "other"),
			group("ns-b", "same-secret-name-elsewhere", "watched"),
		).Build()
	r := &FeedGroupReconciler{Client: c}
	secret := &metav1.PartialObjectMetadata{ObjectMeta: metav1.ObjectMeta{Name: "watched", Namespace: "ns-a"}}
	var got []string
	for _, req := range r.feedGroupsForSecret(t.Context(), secret) {
		got = append(got, req.Namespace+"/"+req.Name)
	}
	slices.Sort(got)
	if want := []string{"ns-a/references-1", "ns-a/references-2"}; !slices.Equal(got, want) {
		t.Fatalf("requests = %v, want %v", got, want)
	}
	if got := r.feedGroupsForSecret(t.Context(), &metav1.PartialObjectMetadata{ObjectMeta: metav1.ObjectMeta{Name: "unreferenced", Namespace: "ns-a"}}); got != nil {
		t.Fatalf("requests = %v, want none for an unreferenced Secret", got)
	}
}

func TestIndexWebhookSecretName(t *testing.T) {
	fg := &v1beta1.FeedGroup{}
	fg.Spec.DiscordWebhookSecretRef.Name = "hook"
	if got := indexWebhookSecretName(fg); !slices.Equal(got, []string{"hook"}) {
		t.Fatalf("index = %v, want [hook]", got)
	}
	if got := indexWebhookSecretName(&corev1.Secret{}); got != nil {
		t.Fatalf("index of a non-FeedGroup = %v, want nil", got)
	}
}

// failingIndexerManager is a manager whose field indexer always fails.
type failingIndexerManager struct {
	ctrl.Manager
	err error
}

func (m failingIndexerManager) GetFieldIndexer() client.FieldIndexer {
	return failingIndexer{err: m.err}
}

type failingIndexer struct{ err error }

func (i failingIndexer) IndexField(context.Context, client.Object, string, client.IndexerFunc) error {
	return i.err
}

var _ = Describe("Webhook Secret index registration", func() {
	It("returns the error when the field index can't be registered", func() {
		mgr, err := ctrl.NewManager(cfg, ctrl.Options{
			Scheme:  k8sClient.Scheme(),
			Metrics: metricsserver.Options{BindAddress: "0"},
		})
		Expect(err).NotTo(HaveOccurred())
		errBoom := errors.New("boom")
		r := &FeedGroupReconciler{Client: mgr.GetClient(), Scheme: mgr.GetScheme(), WatchWebhookSecrets: true}
		Expect(r.SetupWithManager(failingIndexerManager{Manager: mgr, err: errBoom})).To(MatchError(errBoom))
	})
})

func TestWatchNamespaces(t *testing.T) {
	if got := WatchNamespaces(" , "); got != nil {
		t.Errorf("blank flag = %v, want nil (every namespace)", got)
	}
	got := WatchNamespaces("team-a, team-b,,team-a")
	if len(got) != 2 {
		t.Fatalf("got %v, want exactly team-a and team-b", got)
	}
	for _, ns := range []string{"team-a", "team-b"} {
		if _, ok := got[ns]; !ok {
			t.Errorf("missing %q in %v", ns, got)
		}
	}
}

var _ = Describe("Webhook Secret watch", func() {
	It("retries a feed backed off after a permanent send failure once its webhook Secret changes", func() {
		const feedGroupName = "test-feedgroup-secret-rotation"
		const secretName = "discord-webhook-secret-rotation"
		discordServer, _, r := setUpFeedGroup(ctx, testGroup{name: feedGroupName, secret: secretName}, createRSSFeed(testEntry{
			title:   "Delivered After Rotation",
			link:    "https://example.com/delivered-after-rotation",
			pubDate: time.Now().Format(time.RFC1123Z),
			guid:    "delivered-after-rotation",
		}), withRetries("5m", 3))
		discordServer.FailNextRequests(100, http.StatusNotFound)

		feedStatus := func() v1beta1.FeedStatus {
			GinkgoHelper()
			fg := &v1beta1.FeedGroup{}
			Expect(k8sClient.Get(ctx, types.NamespacedName{Name: feedGroupName, Namespace: testNamespace}, fg)).To(Succeed())
			return fg.Status.Feeds[0]
		}

		By("Backing off after the webhook 404s")
		_, err := reconcileFeedGroup(ctx, r, feedGroupName)
		Expect(err).NotTo(HaveOccurred())
		Expect(feedStatus().BackoffUntil).NotTo(BeNil())
		attempts := discordServer.DeliveryAttempts()

		By("Staying backed off while the Secret is unchanged")
		_, err = reconcileFeedGroup(ctx, r, feedGroupName)
		Expect(err).NotTo(HaveOccurred())
		Expect(feedStatus().BackoffUntil).NotTo(BeNil())
		Expect(discordServer.DeliveryAttempts()).To(Equal(attempts))

		By("Replacing the webhook URL in the Secret")
		discordServer.FailNextRequests(0, 0)
		secret := &corev1.Secret{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: secretName, Namespace: testNamespace}, secret)).To(Succeed())
		secret.Data[secretURLKey] = []byte(discordServer.URL() + "\n")
		Expect(k8sClient.Update(ctx, secret)).To(Succeed())

		By("Retrying immediately and delivering the entry")
		_, err = reconcileFeedGroupNow(ctx, r, feedGroupName)
		Expect(err).NotTo(HaveOccurred())
		fs := feedStatus()
		Expect(fs.BackoffUntil).To(BeNil())
		Expect(fs.RetryCount).To(BeZero())
		Expect(discordServer.MessageCount()).To(Equal(1))
	})

	// rotateUnderManager runs the real controller under a manager configured
	// like cmd/main.go, backs a feed off on a 404 webhook, then replaces the
	// URL in its Secret. With the watch it must deliver within seconds; without
	// it nothing may happen before the group's next scheduled reconcile (30m).
	rotateUnderManager := func(watchNamespace string, watchWebhookSecrets bool) {
		By("Starting a manager configured like cmd/main.go, scoped to a private namespace")
		// Atomics rather than MockDiscordServer: here the handler runs on the
		// server's goroutines while the spec flips and reads its state.
		var failing atomic.Bool
		var delivered atomic.Int32
		failing.Store(true)
		// In-memory, like MockDiscordServer: its client sends webhookURL's
		// discord.com host here, so the production allowlist is unchanged. It
		// routes every host here, so only webhookURL counts as a delivery.
		webhookPath := fmt.Sprintf("/api/webhooks/%d/mock-token", mockWebhookIDs.Add(1))
		webhookURL := "https://" + mockWebhookHost + webhookPath
		discordServer := httptest.NewTestServer(GinkgoTB(), http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if failing.Load() || r.Host != mockWebhookHost || r.URL.Path != webhookPath {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			delivered.Add(1)
			w.WriteHeader(http.StatusNoContent)
		}))
		rssServer := NewMockRSSServer(createRSSFeed(testEntry{
			title:   "Delivered After Rotation Under A Manager",
			link:    "https://example.com/delivered-after-rotation-manager",
			pubDate: time.Now().Format(time.RFC1123Z),
			guid:    "delivered-after-rotation-manager",
		}))
		DeferCleanup(rssServer.Close)

		Expect(k8sClient.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: watchNamespace}})).To(Succeed())
		mgr, err := ctrl.NewManager(cfg, ctrl.Options{
			Scheme:  k8sClient.Scheme(),
			Metrics: metricsserver.Options{BindAddress: "0"},
			Client: client.Options{Cache: &client.CacheOptions{
				DisableFor: []client.Object{&corev1.Secret{}},
			}},
			Cache: cache.Options{
				DefaultNamespaces: map[string]cache.Config{watchNamespace: {}},
				DefaultTransform:  StripMetadataOnlyAnnotations(),
			},
			Controller: config.Controller{SkipNameValidation: new(true)},
		})
		Expect(err).NotTo(HaveOccurred())
		Expect((&FeedGroupReconciler{
			Client:               mgr.GetClient(),
			Scheme:               mgr.GetScheme(),
			RSSClient:            testRSSClient(),
			DiscordClientBuilder: NewDiscordClientBuilder(discordServer.Client(), nil),
			WatchWebhookSecrets:  watchWebhookSecrets,
		}).SetupWithManager(mgr)).To(Succeed())

		mgrCtx, stop := context.WithCancel(ctx)
		done := make(chan struct{})
		go func() {
			defer GinkgoRecover()
			defer close(done)
			Expect(mgr.Start(mgrCtx)).To(Succeed())
		}()
		DeferCleanup(func() {
			stop()
			Eventually(done).Should(BeClosed())
		})

		By("Creating a FeedGroup whose webhook 404s, so it backs off for well over the spec's runtime")
		secret := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Name: "rotated-webhook", Namespace: watchNamespace},
			Data:       map[string][]byte{secretURLKey: []byte(webhookURL)},
		}
		Expect(k8sClient.Create(ctx, secret)).To(Succeed())
		fg := newTestFeedGroup(testGroup{name: "rotated-webhook-feed", secret: secret.Name}, rssServer.URL(), withRetries("5m", 3))
		fg.Namespace = watchNamespace
		Expect(k8sClient.Create(ctx, fg)).To(Succeed())

		feedStatus := func() v1beta1.FeedStatus {
			var got v1beta1.FeedGroup
			if err := k8sClient.Get(ctx, client.ObjectKeyFromObject(fg), &got); err != nil || len(got.Status.Feeds) == 0 {
				return v1beta1.FeedStatus{}
			}
			return got.Status.Feeds[0]
		}
		Eventually(func() *metav1.Time { return feedStatus().BackoffUntil }, 10*time.Second, 100*time.Millisecond).ShouldNot(BeNil())
		Expect(delivered.Load()).To(BeZero())

		By("Replacing the webhook URL in the Secret")
		failing.Store(false)
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(secret), secret)).To(Succeed())
		secret.Data[secretURLKey] = []byte(webhookURL + "\n")
		Expect(k8sClient.Update(ctx, secret)).To(Succeed())

		if !watchWebhookSecrets {
			Consistently(delivered.Load, 3*time.Second, 100*time.Millisecond).Should(BeZero(),
				"without --watch-webhook-secrets a Secret change must not wake the FeedGroup")
			Expect(feedStatus().BackoffUntil).NotTo(BeNil())
			return
		}
		Eventually(delivered.Load, 10*time.Second, 100*time.Millisecond).Should(BeNumerically("==", 1))
		Eventually(func() *metav1.Time { return feedStatus().BackoffUntil }, 10*time.Second, 100*time.Millisecond).Should(BeNil())
	}

	It("is woken by a Secret change under a running manager with --watch-webhook-secrets", func() {
		rotateUnderManager("secret-watch", true)
	})

	It("is not woken by a Secret change without --watch-webhook-secrets (the default: get-only on Secrets)", func() {
		rotateUnderManager("secret-watch-off", false)
	})
})
