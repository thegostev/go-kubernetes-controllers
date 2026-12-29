package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"go.uber.org/zap/zapcore"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	metrics "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	"github.com/thegostev/go-kubernetes-controllers/pkg/controller"
	"github.com/thegostev/go-kubernetes-controllers/pkg/k8s"
)

var (
	disableLeaderElection, frontendPages bool
	metricsPort                          int
	probeAddress                         string
)

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Log Deployment reconciliations in one namespace",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		level := strings.ToLower(logLevel)
		if level == "trace" {
			level = "debug"
		}
		zapLevel, err := zapcore.ParseLevel(level)
		if err != nil {
			return err
		}
		ctrl.SetLogger(zap.New(zap.Level(zapLevel)))
		cfg, err := k8s.LoadConfig(&config)
		if err != nil {
			return err
		}
		metricsAddr := "0"
		if metricsPort != 0 {
			metricsAddr = fmt.Sprintf("127.0.0.1:%d", metricsPort)
		}
		mgr, err := ctrl.NewManager(cfg, ctrl.Options{
			Scheme:                  k8s.NewScheme(),
			Cache:                   cache.Options{DefaultNamespaces: map[string]cache.Config{namespace: {}}},
			LeaderElection:          !disableLeaderElection,
			LeaderElectionNamespace: namespace,
			LeaderElectionID:        "go-k8s-ctrl-leader-election",
			Metrics:                 metrics.Options{BindAddress: metricsAddr},
			HealthProbeBindAddress:  probeAddress,
		})
		if err != nil {
			return err
		}
		if err := mgr.AddHealthzCheck("ping", healthz.Ping); err != nil {
			return err
		}
		if err := mgr.AddReadyzCheck("ping", healthz.Ping); err != nil {
			return err
		}
		if err := controller.SetupDeploymentController(mgr); err != nil {
			return err
		}
		if frontendPages {
			if err := controller.SetupFrontendPageController(mgr); err != nil {
				return err
			}
		}
		return mgr.Start(ctrl.SetupSignalHandler())
	},
}

func init() {
	rootCmd.AddCommand(serverCmd)
	flags := serverCmd.Flags()
	flags.BoolVar(&disableLeaderElection, "disable-leader-election", false, "Run a single local instance without a Lease")
	flags.BoolVar(&frontendPages, "frontend-pages", false, "Update FrontendPage status (requires the example CRD)")
	flags.IntVar(&metricsPort, "metrics-port", 8081, "Loopback metrics port (0 disables metrics)")
	flags.StringVar(&probeAddress, "health-probe-bind-address", "0", "Bind address for health probes (0 disables probes)")
}
