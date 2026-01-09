// Package main is the entry point for the PostgreSQL provider.
package main

import (
	"os"
	"path/filepath"
	"time"

	"github.com/crossplane/crossplane-runtime/pkg/controller"
	"github.com/crossplane/crossplane-runtime/pkg/feature"
	"github.com/crossplane/crossplane-runtime/pkg/logging"
	"github.com/crossplane/crossplane-runtime/pkg/ratelimiter"
	"github.com/alecthomas/kingpin/v2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"

	"github.com/crossplane-contrib/provider-postgresql/apis"
	configcontroller "github.com/crossplane-contrib/provider-postgresql/internal/controller/config"
	"github.com/crossplane-contrib/provider-postgresql/internal/controller/postgresql/database"
	"github.com/crossplane-contrib/provider-postgresql/internal/controller/postgresql/defaultprivileges"
	"github.com/crossplane-contrib/provider-postgresql/internal/controller/postgresql/extension"
	"github.com/crossplane-contrib/provider-postgresql/internal/controller/postgresql/grant"
	"github.com/crossplane-contrib/provider-postgresql/internal/controller/postgresql/publication"
	"github.com/crossplane-contrib/provider-postgresql/internal/controller/postgresql/role"
	"github.com/crossplane-contrib/provider-postgresql/internal/controller/postgresql/rowlevelsecurity"
	"github.com/crossplane-contrib/provider-postgresql/internal/controller/postgresql/schema"
	"github.com/crossplane-contrib/provider-postgresql/internal/controller/postgresql/subscription"
)

func main() {
	var (
		app            = kingpin.New(filepath.Base(os.Args[0]), "Crossplane PostgreSQL Provider").DefaultEnvars()
		debug          = app.Flag("debug", "Run with debug logging.").Short('d').Bool()
		syncPeriod     = app.Flag("sync", "Controller manager sync period such as 300ms, 1.5h, or 2h45m").Short('s').Default("1h").Duration()
		pollInterval   = app.Flag("poll", "Poll interval controls how often an individual resource should be checked for drift.").Default("10m").Duration()
		leaderElection = app.Flag("leader-election", "Use leader election for the controller manager.").Short('l').Default("false").Envar("LEADER_ELECTION").Bool()
		maxReconcile   = app.Flag("max-reconcile-rate", "The global maximum rate per second at which resources may be checked for drift from the desired state.").Default("10").Int()
	)
	kingpin.MustParse(app.Parse(os.Args[1:]))

	zl := zap.New(zap.UseDevMode(*debug))
	log := logging.NewLogrLogger(zl.WithName("provider-postgresql"))
	ctrl.SetLogger(zl)

	cfg, err := ctrl.GetConfig()
	kingpin.FatalIfError(err, "Cannot get API server rest config")

	mgr, err := ctrl.NewManager(cfg, ctrl.Options{
		LeaderElection:   *leaderElection,
		LeaderElectionID: "crossplane-leader-election-provider-postgresql",
		Cache: cache.Options{
			SyncPeriod: syncPeriod,
		},
	})
	kingpin.FatalIfError(err, "Cannot create controller manager")

	// Add schemes
	kingpin.FatalIfError(apis.AddToScheme(mgr.GetScheme()), "Cannot add APIs to scheme")

	o := controller.Options{
		Logger:                  log,
		MaxConcurrentReconciles: *maxReconcile,
		PollInterval:            *pollInterval,
		GlobalRateLimiter:       ratelimiter.NewGlobal(*maxReconcile),
		Features:                &feature.Flags{},
	}

	// Setup controllers
	kingpin.FatalIfError(configcontroller.Setup(mgr, o), "Cannot setup ProviderConfig controller")
	kingpin.FatalIfError(database.Setup(mgr, o), "Cannot setup Database controller")
	kingpin.FatalIfError(role.Setup(mgr, o), "Cannot setup Role controller")
	kingpin.FatalIfError(schema.Setup(mgr, o), "Cannot setup Schema controller")
	kingpin.FatalIfError(grant.Setup(mgr, o), "Cannot setup Grant controller")
	kingpin.FatalIfError(defaultprivileges.Setup(mgr, o), "Cannot setup DefaultPrivileges controller")
	kingpin.FatalIfError(extension.Setup(mgr, o), "Cannot setup Extension controller")
	kingpin.FatalIfError(publication.Setup(mgr, o), "Cannot setup Publication controller")
	kingpin.FatalIfError(subscription.Setup(mgr, o), "Cannot setup Subscription controller")
	kingpin.FatalIfError(rowlevelsecurity.Setup(mgr, o), "Cannot setup RowLevelSecurity controller")

	log.Info("Starting provider", "sync-period", syncPeriod.String(), "poll-interval", pollInterval.String())
	kingpin.FatalIfError(mgr.Start(ctrl.SetupSignalHandler()), "Cannot start controller manager")
}

func init() {
	// Ensure we have a valid time package import
	_ = time.Second
}
