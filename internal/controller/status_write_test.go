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
	"fmt"
	"net/http"
	"runtime"
	"strings"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/types"

	rss2discordv1beta1 "github.com/maverickd650-labs/rss2discord/api/v1beta1"
	"github.com/maverickd650-labs/rss2discord/internal/rss"
)

// cannedFetcher answers every fetch of a URL with the same outcome, whatever
// validators it is sent.
type cannedFetcher map[string]fetchOutcome

func (f cannedFetcher) FetchEntries(_ context.Context, url string, _ rss.CacheValidators) (rss.FetchResult, error) {
	out := f[url]
	out.result.Entries = append([]rss.Entry(nil), out.result.Entries...)
	return out.result, out.err
}

// A status write the API server rejects loses the record of what the pass
// posted, so every feed of the group would be posted again on each retry. These
// specs run against a real API server because its schema and patch decoding are
// what reject the values.
var _ = Describe("Status writes with values the API server would reject", func() {
	const (
		healthyURL = "https://healthy.example.com/feed.xml"
		oddURL     = "https://odd.example.com/feed.xml"
	)
	specs := 0

	DescribeTable("should record what was posted, so nothing in the group is posted twice",
		func(odd fetchOutcome, wantPosts int, check func(rss2discordv1beta1.FeedStatus)) {
			specs++
			name := fmt.Sprintf("test-feedgroup-unstorable-%d", specs)
			createWebhookSecret(ctx, name, "https://discord.com/api/webhooks/1/token")
			Expect(k8sClient.Create(ctx, newTestFeedGroupFeeds(testGroup{name: name, secret: name}, []rss2discordv1beta1.FeedSpec{
				{Name: "healthy", URL: healthyURL},
				{Name: "odd", URL: oddURL},
			}))).To(Succeed())

			sender := &fakeSender{}
			reconciler := newTestReconciler(nil)
			reconciler.RSSClient = cannedFetcher{
				healthyURL: {result: rss.FetchResult{Entries: []rss.Entry{guidEntry("healthy", 0)}}},
				oddURL:     odd,
			}
			reconciler.DiscordClientBuilder = func(string) MessageSender { return sender }

			for range 3 {
				_, err := reconcileFeedGroup(ctx, reconciler, name)
				Expect(err).NotTo(HaveOccurred())
			}
			Expect(sender.sent).To(HaveLen(wantPosts))

			var fg rss2discordv1beta1.FeedGroup
			Expect(k8sClient.Get(ctx, types.NamespacedName{Name: name, Namespace: testNamespace}, &fg)).To(Succeed())
			check(fg.Status.Feeds[1])
		},
		// The first and third entries pin the limits to the CRD's: a value at
		// the limit is stored as it is.
		Entry("ETag at the limit", withValidators(strings.Repeat("é", maxETagChars), ""), 2, wantValidators(strings.Repeat("é", maxETagChars), "")),
		Entry("ETag over the limit", withValidators(strings.Repeat("e", maxETagChars+1), ""), 2, wantValidators("", "")),
		Entry("Last-Modified at the limit", withValidators("", strings.Repeat("m", maxLastModifiedChars)), 2, wantValidators("", strings.Repeat("m", maxLastModifiedChars))),
		Entry("Last-Modified over the limit", withValidators("", strings.Repeat("m", maxLastModifiedChars+1)), 2, wantValidators("", "")),
		Entry("304 with an ETag over the limit",
			fetchOutcome{result: rss.FetchResult{NotModified: true, ETag: strings.Repeat("e", maxETagChars+1)}}, 1, wantValidators("", "")),
		Entry("ETag with a control character", withValidators("\"a\u0092b\"", ""), 2, wantValidators("", "")),
		Entry("entry ID with a C1 control character", withEntryID("it\u0092s"), 2, wantWatermarkOf("it\u0092s")),
		Entry("entry ID with DEL", withEntryID("it\x7fs"), 2, wantWatermarkOf("it\x7fs")),
		Entry("entry ID with a noncharacter", withEntryID("it\uffffs"), 2, wantWatermarkOf("it\uffffs")),
		// YAML folds U+0085 into a space instead of rejecting it.
		Entry("entry ID with NEL", withEntryID("it\u0085s"), 2, wantWatermarkOf("it\u0085s")),
		Entry("entry ID with ordinary non-ASCII text", withEntryID("caf\u00e9\u2028\ufeff\U0001F600"), 2, func(fs rss2discordv1beta1.FeedStatus) {
			Expect(fs.LastSeenEntry).To(Equal("caf\u00e9\u2028\ufeff\U0001F600"))
		}),
		Entry("error body with control characters",
			fetchOutcome{err: &rss.HTTPStatusError{StatusCode: http.StatusServiceUnavailable, Status: "503", Body: "a\x7fb\u0092c\ufffed"}}, 1,
			func(fs rss2discordv1beta1.FeedStatus) {
				Expect(fs.LastError).To(HaveSuffix("a\ufffdb\ufffdc\ufffdd"))
			}),
	)
})

// killedFetcher is a cannedFetcher whose fetch of killAt stands for the pod being
// killed: it calls onKill once the feeds ahead of it have been handled.
type killedFetcher struct {
	cannedFetcher
	killAt string
	onKill func()
}

func (f killedFetcher) FetchEntries(ctx context.Context, url string, v rss.CacheValidators) (rss.FetchResult, error) {
	if url == f.killAt {
		f.onKill()
	}
	return f.cannedFetcher.FetchEntries(ctx, url, v)
}

// A pod killed part-way through a pass never settles it. What it had posted must
// already be on the API server, or the next pod posts it again.
var _ = Describe("A pod killed while later feeds are still being fetched", func() {
	It("should leave what it posted recorded, so the next pod doesn't post it again", func() {
		const (
			name      = "test-feedgroup-killed"
			postedURL = "https://posted.example.com/feed.xml"
			slowURL   = "https://slow.example.com/feed.xml"
		)
		key := types.NamespacedName{Name: name, Namespace: testNamespace}
		createWebhookSecret(ctx, name, "https://discord.com/api/webhooks/1/token")
		Expect(k8sClient.Create(ctx, newTestFeedGroupFeeds(testGroup{name: name, secret: name}, []rss2discordv1beta1.FeedSpec{
			{Name: "posted", URL: postedURL},
			{Name: "slow", URL: slowURL},
		}))).To(Succeed())
		feeds := cannedFetcher{
			postedURL: {result: rss.FetchResult{Entries: []rss.Entry{guidEntry("posted", 0)}}},
			slowURL:   {result: rss.FetchResult{Entries: []rss.Entry{guidEntry("slow", 0)}}},
		}
		newPod := func(fetcher FeedFetcher, sender MessageSender) *FeedGroupReconciler {
			r := newTestReconciler(nil)
			r.RSSClient = fetcher
			r.DiscordClientBuilder = func(string) MessageSender { return sender }
			return r
		}

		By("killing the first pod once the first feed's post is saved")
		saved := make(chan rss2discordv1beta1.FeedGroup, 1)
		killed := newPod(killedFetcher{cannedFetcher: feeds, killAt: slowURL, onKill: func() {
			defer GinkgoRecover()
			var fg rss2discordv1beta1.FeedGroup
			Eventually(func(g Gomega) {
				g.Expect(k8sClient.Get(ctx, key, &fg)).To(Succeed())
				g.Expect(fg.Status.Feeds).To(HaveLen(2))
				g.Expect(fg.Status.Feeds[0].LastSent).NotTo(BeEmpty())
			}).Should(Succeed())
			saved <- fg
			runtime.Goexit()
		}}, &fakeSender{})
		go func() { _, _ = reconcileFeedGroup(ctx, killed, name) }()
		var fg rss2discordv1beta1.FeedGroup
		Eventually(saved).Should(Receive(&fg))
		Expect(fg.Status.ObservedGeneration).To(BeZero(), "the pass was not settled, so the spec change must stay pending")
		Expect(fg.Status.Feeds[1].LastChecked).To(BeNil())

		By("reconciling with the next pod")
		next := &fakeSender{}
		_, err := reconcileFeedGroup(ctx, newPod(feeds, next), name)
		Expect(err).NotTo(HaveOccurred())
		Expect(next.sent).To(HaveLen(1), "only the slow feed's entry is still to be posted")
	})
})

// withValidators is a fetch of one entry with the given cache validators.
func withValidators(etag, lastModified string) fetchOutcome {
	return fetchOutcome{result: rss.FetchResult{Entries: []rss.Entry{guidEntry("odd", 0)}, ETag: etag, LastModified: lastModified}}
}

// withEntryID is a fetch of one entry identified by id.
func withEntryID(id string) fetchOutcome {
	return fetchOutcome{result: rss.FetchResult{Entries: []rss.Entry{guidEntry(id, 0)}}}
}

func wantValidators(etag, lastModified string) func(rss2discordv1beta1.FeedStatus) {
	return func(fs rss2discordv1beta1.FeedStatus) {
		GinkgoHelper()
		Expect(fs.ETag).To(Equal(etag))
		Expect(fs.LastModified).To(Equal(lastModified))
	}
}

func wantWatermarkOf(id string) func(rss2discordv1beta1.FeedStatus) {
	return func(fs rss2discordv1beta1.FeedStatus) {
		GinkgoHelper()
		Expect(fs.LastSeenEntry).To(HavePrefix("sha256:"))
		Expect(fs.LastSeenEntry).To(Equal(clampWatermark(id)))
	}
}

// TestPersistValidators_ClearsWhatItCannotStore checks that a validator the
// status can't hold replaces the stored one with nothing, rather than leaving
// an out-of-date one behind, while a missing header leaves it alone.
func TestPersistValidators_ClearsWhatItCannotStore(t *testing.T) {
	const stored = "stored"
	for _, tc := range []struct{ name, header, want string }{
		{"missing", "", stored},
		{"storable", "next", "next"},
		{"too long", strings.Repeat("x", maxETagChars+1), ""},
		{"control character", "a\x7fb", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := &rss2discordv1beta1.FeedStatus{ETag: stored, LastModified: stored}
			fetch := rss.FetchResult{NotModified: true, ETag: tc.header, LastModified: tc.header}
			openFeedSync(fs, fetch, feedSyncSpec{}).close(syncNotModified)
			if fs.ETag != tc.want || fs.LastModified != tc.want {
				t.Fatalf("validators = %q / %q, want both %q", fs.ETag, fs.LastModified, tc.want)
			}
		})
	}
}
