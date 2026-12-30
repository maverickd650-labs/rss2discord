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

package main

import (
	"context"
	"crypto/tls"
	"flag"
	"net/http"
	"os"

	// Import all Kubernetes client auth plugins (e.g. Azure, GCP, OIDC, etc.)
	// to ensure that exec-entrypoint and run can make use of them.
	_ "k8s.io/client-go/plugin/pkg/client/auth"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/metrics/filters"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	rss2discordv1beta1 "github.com/maverickd650-labs/rss2discord/api/v1beta1"
	"github.com/maverickd650-labs/rss2discord/internal/controller"
	"github.com/maverickd650-labs/rss2discord/internal/discord"
	"github.com/maverickd650-labs/rss2discord/internal/rss"
	"github.com/maverickd650-labs/rss2discord/internal/telemetry"
	// +kubebuilder:scaffold:imports
)

var (
	scheme   = runtime.NewScheme()
	setupLog = ctrl.Log.WithName("setup")
)

func init() {
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))

	utilruntime.Must(rss2discordv1beta1.AddToScheme(scheme))
	// +kubebuilder:scaffold:scheme
}

// exitOnError logs err with msg and the given key/value pairs and exits the
// process if err is non-nil, mirroring the manager's own fatal-error handling.
func exitOnError(err error, msg string, keysAndValues ...any) {
	if err != nil {
		setupLog.Error(err, msg, keysAndValues...)
		os.Exit(1)
	}
}

// newMetricsServerOptions builds the controller-runtime metrics server
// configuration from the equivalent command-line flags.
func newMetricsServerOptions(metricsAddr string, secureMetrics bool, tlsOpts []func(*tls.Config),
	metricsCertPath, metricsCertName, metricsCertKey string) metricsserver.Options {
	// Metrics endpoint is enabled in 'config/default/kustomization.yaml'. The Metrics options configure the server.
	// More info:
	// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.25.0/pkg/metrics/server
	// - https://book.kubebuilder.io/reference/metrics.html
	metricsServerOptions := metricsserver.Options{
		BindAddress:   metricsAddr,
		SecureServing: secureMetrics,
		TLSOpts:       tlsOpts,
	}

	if secureMetrics {
		// FilterProvider is used to protect the metrics endpoint with authn/authz.
		// These configurations ensure that only authorized users and service accounts
		// can access the metrics endpoint. The RBAC are configured in 'config/rbac/kustomization.yaml'. More info:
		// https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.25.0/pkg/metrics/filters#WithAuthenticationAndAuthorization
		metricsServerOptions.FilterProvider = filters.WithAuthenticationAndAuthorization
	}

	// If the certificate is not specified, controller-runtime will automatically
	// generate self-signed certificates for the metrics server. While convenient for development and testing,
	// this setup is not recommended for production.
	//
	// TODO(user): If you enable certManager, uncomment the following lines:
	// - [METRICS-WITH-CERTS] at config/default/kustomization.yaml to generate and use certificates
	// managed by cert-manager for the metrics server.
	// - [PROMETHEUS-WITH-CERTS] at config/prometheus/kustomization.yaml for TLS certification.
	if len(metricsCertPath) > 0 {
		setupLog.Info("Initializing metrics certificate watcher using provided certificates",
			"metrics-cert-path", metricsCertPath, "metrics-cert-name", metricsCertName, "metrics-cert-key", metricsCertKey)

		metricsServerOptions.CertDir = metricsCertPath
		metricsServerOptions.CertName = metricsCertName
		metricsServerOptions.KeyName = metricsCertKey
	}

	return metricsServerOptions
}

// metricsTLSOptions returns the metrics server's TLS options: HTTP/2 is off
// unless enableHTTP2 is set.
func metricsTLSOptions(enableHTTP2 bool) []func(*tls.Config) {
	if enableHTTP2 {
		return nil
	}
	// if the enable-http2 flag is false (the default), http/2 should be disabled
	// due to its vulnerabilities. More specifically, disabling http/2 will
	// prevent from being vulnerable to the HTTP/2 Stream Cancellation and
	// Rapid Reset CVEs. For more information see:
	// - https://github.com/advisories/GHSA-qppj-fm5r-hxr3
	// - https://github.com/advisories/GHSA-4374-p667-p6c8
	return []func(*tls.Config){func(c *tls.Config) {
		setupLog.Info("Disabling HTTP/2")
		c.NextProtos = []string{"http/1.1"}
	}}
}

func main() {
	var metricsAddr string
	var metricsCertPath, metricsCertName, metricsCertKey string
	var enableLeaderElection bool
	var probeAddr string
	var secureMetrics bool
	var enableHTTP2 bool
	var maxConcurrentFeedGroupReconciles int
	var otlpEndpoint string
	var watchNamespaces string
	var watchWebhookSecrets bool
	var extraWebhookHosts string
	flag.StringVar(&metricsAddr, "metrics-bind-address", "0", "The address the metrics endpoint binds to. "+
		"Use :8443 for HTTPS or :8080 for HTTP, or leave as 0 to disable the metrics service.")
	flag.StringVar(&probeAddr, "health-probe-bind-address", ":8081", "The address the probe endpoint binds to.")
	flag.BoolVar(&enableLeaderElection, "leader-elect", false,
		"Enable leader election for controller manager. "+
			"Enabling this will ensure there is only one active controller manager.")
	flag.BoolVar(&secureMetrics, "metrics-secure", true,
		"If set, the metrics endpoint is served securely via HTTPS. Use --metrics-secure=false to use HTTP instead.")
	flag.StringVar(&metricsCertPath, "metrics-cert-path", "",
		"The directory that contains the metrics server certificate.")
	flag.StringVar(&metricsCertName, "metrics-cert-name", "tls.crt", "The name of the metrics server certificate file.")
	flag.StringVar(&metricsCertKey, "metrics-cert-key", "tls.key", "The name of the metrics server key file.")
	flag.BoolVar(&enableHTTP2, "enable-http2", false,
		"If set, HTTP/2 will be enabled for the metrics server")
	flag.IntVar(&maxConcurrentFeedGroupReconciles, "max-concurrent-feedgroup-reconciles", 1,
		"The maximum number of FeedGroups the controller will reconcile concurrently.")
	flag.StringVar(&otlpEndpoint, "otlp-endpoint", "",
		"OTLP/gRPC endpoint (host:port) to export traces to for outbound RSS fetch and Discord webhook "+
			"requests. Leave empty to disable tracing entirely.")
	flag.StringVar(&watchNamespaces, "watch-namespaces", "",
		"Comma-separated namespaces to watch for FeedGroups and their webhook Secrets. Empty watches every "+
			"namespace. When set, grant the manager's RBAC as a Role in exactly these namespaces instead of a "+
			"ClusterRole: limiting the watch alone does not limit what the service account may read.")
	flag.BoolVar(&watchWebhookSecrets, "watch-webhook-secrets", false,
		"Watch webhook Secrets (metadata only) so a FeedGroup backed off after a permanent send failure "+
			"retries as soon as its Secret changes, instead of on its next scheduled reconcile. Requires list "+
			"and watch on Secrets in every watched namespace; the Helm chart enables it, and that grant, only "+
			"for namespace-scoped installs unless rbac.clusterWideSecretWatch is set.")
	flag.StringVar(&extraWebhookHosts, "extra-webhook-hosts", "",
		"Comma-separated hosts (host or host:port, port 443 if omitted) that webhook URLs may point at besides "+
			"Discord's own, for servers with a Discord-compatible webhook API such as Fluxer. HTTPS is always "+
			"required. Anyone who can create a FeedGroup and its Secret can then post to these hosts.")
	// Development defaults to false so production deployments get
	// structured JSON logs at info level rather than zap's human-oriented
	// console encoder with debug-level and stack-traced warnings. Pass
	// -zap-devel to opt into the development encoder locally.
	opts := zap.Options{
		Development: false,
	}
	opts.BindFlags(flag.CommandLine)
	flag.Parse()

	ctrl.SetLogger(zap.New(zap.UseFlagOptions(&opts)))

	extraHosts, err := discord.ParseExtraHosts(extraWebhookHosts)
	exitOnError(err, "Invalid --extra-webhook-hosts")

	metricsServerOptions := newMetricsServerOptions(metricsAddr, secureMetrics, metricsTLSOptions(enableHTTP2),
		metricsCertPath, metricsCertName, metricsCertKey)

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme: scheme,
		Client: client.Options{
			// The webhook URL Secret is only ever read by name, so route full
			// Secret reads around the informer cache: caching them would hold
			// every Secret's data in memory, cluster-wide. Changes are noticed
			// through a separate metadata-only watch (see SetupWithManager).
			Cache: &client.CacheOptions{
				DisableFor: []client.Object{&corev1.Secret{}},
			},
		},
		Cache: cache.Options{
			// Empty (every namespace) unless --watch-namespaces is set.
			DefaultNamespaces: controller.WatchNamespaces(watchNamespaces),
			// Keeps Secret data that kubectl copies into an annotation out of
			// the metadata-only Secret watch's cache.
			DefaultTransform: controller.StripMetadataOnlyAnnotations(),
		},
		Metrics:                metricsServerOptions,
		HealthProbeBindAddress: probeAddr,
		LeaderElection:         enableLeaderElection,
		LeaderElectionID:       "ca714037.rss2discord.maverickd650.dev",
		// LeaderElectionReleaseOnCancel makes the leader step down voluntarily
		// when the Manager ends, so a new leader doesn't wait LeaseDuration. That
		// is safe only if the binary exits right after the Manager stops, and
		// this one does: mgr.Start is the last call in main, with no deferred
		// work or cleanup after it. The lease is released after the Manager has
		// stopped its runnables, so no reconcile outlives it.
		LeaderElectionReleaseOnCancel: true,
	})
	exitOnError(err, "Failed to start manager")

	transportWrap := setupTracing(mgr, otlpEndpoint)

	// The RSS client and Discord HTTP client are constructed once here and
	// shared across every reconcile, so keep-alive connections to feed/webhook
	// hosts are pooled instead of being torn down and rebuilt every time. The
	// Discord builder owns the one shared rate limiter for every sender it
	// creates, so a 429 seen by one FeedGroup also holds off every other
	// FeedGroup sharing that webhook.
	rssClient := rss.NewClientWithTransportWrap(transportWrap)
	discordHTTPClient := discord.NewHTTPClientWithTransportWrap(transportWrap)

	err = (&controller.FeedGroupReconciler{
		Client:                  mgr.GetClient(),
		Scheme:                  mgr.GetScheme(),
		RSSClient:               rssClient,
		DiscordClientBuilder:    controller.NewDiscordClientBuilder(discordHTTPClient, extraHosts),
		MaxConcurrentReconciles: maxConcurrentFeedGroupReconciles,
		WatchWebhookSecrets:     watchWebhookSecrets,
	}).SetupWithManager(mgr)
	exitOnError(err, "Failed to create controller", "controller", "feedgroup")
	// +kubebuilder:scaffold:builder

	exitOnError(mgr.AddHealthzCheck("healthz", healthz.Ping), "Failed to set up health check")
	exitOnError(mgr.AddReadyzCheck("readyz", healthz.Ping), "Failed to set up ready check")

	setupLog.Info("Starting manager")
	exitOnError(mgr.Start(ctrl.SetupSignalHandler()), "Failed to run manager")
}

// setupTracing returns the transport wrapper that traces outbound RSS and
// Discord requests, and registers the tracer's shutdown with mgr. Tracing is
// opt-in: with no --otlp-endpoint it returns nil, and
// rss.NewClientWithTransportWrap / discord.NewHTTPClientWithTransportWrap then
// behave exactly like the unwrapped constructors they replace.
func setupTracing(mgr manager.Manager, otlpEndpoint string) func(http.RoundTripper) http.RoundTripper {
	if otlpEndpoint == "" {
		return nil
	}
	tp, shutdown, err := telemetry.Setup(context.Background(), otlpEndpoint)
	exitOnError(err, "Failed to set up tracing", "otlp-endpoint", otlpEndpoint)

	exitOnError(mgr.Add(manager.RunnableFunc(func(ctx context.Context) error {
		<-ctx.Done()
		return shutdown(context.Background())
	})), "Failed to register tracer shutdown")
	return telemetry.HTTPTransportWrap(tp)
}
