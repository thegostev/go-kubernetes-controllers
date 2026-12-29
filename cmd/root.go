package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
	"k8s.io/apimachinery/pkg/util/validation"

	"github.com/thegostev/go-kubernetes-controllers/internal/types"
	"github.com/thegostev/go-kubernetes-controllers/pkg/k8s"
)

var (
	namespace, logLevel string
	config              types.ClientConfig
)

var rootCmd = &cobra.Command{
	Use:          "controller",
	Short:        "Inspect Kubernetes Deployments in one namespace",
	SilenceUsage: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if len(validation.IsDNS1123Label(namespace)) > 0 {
			return fmt.Errorf("invalid namespace %q", namespace)
		}
		level, err := zerolog.ParseLevel(strings.ToLower(logLevel))
		if err != nil || level < zerolog.TraceLevel || level > zerolog.ErrorLevel {
			return fmt.Errorf("invalid log level %q", logLevel)
		}
		zerolog.SetGlobalLevel(level)
		return config.Validate()
	},
}

func Execute() {
	log.Logger = log.Output(os.Stderr)
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	flags := rootCmd.PersistentFlags()
	flags.StringVarP(&namespace, "namespace", "n", "default", "Namespace to inspect")
	flags.StringVar(&config.KubeconfigPath, "kubeconfig", "", "Path to a kubeconfig file")
	flags.BoolVar(&config.InCluster, "in-cluster", false, "Use the pod service account")
	rootCmd.MarkFlagsMutuallyExclusive("kubeconfig", "in-cluster")
	flags.StringVar(&logLevel, "log-level", "info", "Log level (trace, debug, info, warn, error)")
}

func newClient() (*k8s.Client, error) {
	return k8s.NewClient(&config)
}
