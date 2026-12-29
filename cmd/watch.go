package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"

	"github.com/thegostev/go-kubernetes-controllers/internal/types"
	"github.com/thegostev/go-kubernetes-controllers/pkg/informer"
)

var (
	watchResync  time.Duration
	watchWorkers int
)

var watchCmd = &cobra.Command{
	Use:   "watch",
	Short: "Watch Kubernetes deployments",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return watchDeployments()
	},
}

func watchDeployments() error {
	logger := log.With().Str("component", "watch-command").Logger()

	client, err := newClient()
	if err != nil {
		logger.Error().Err(err).Msg("failed to create kubernetes client")
		return fmt.Errorf("failed to create kubernetes client: %w", err)
	}

	// Create informer configuration
	informerConfig := &types.InformerConfig{
		Namespace:    namespace,
		ResyncPeriod: watchResync,
		Workers:      watchWorkers,
	}

	// Create informer
	inf, err := informer.NewInformer(client.GetClientset(), informerConfig)
	if err != nil {
		logger.Error().Err(err).Msg("failed to create informer")
		return fmt.Errorf("failed to create informer: %w", err)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// Start informer
	if err := inf.Start(ctx); err != nil {
		logger.Error().Err(err).Msg("failed to start informer")
		return fmt.Errorf("failed to start informer: %w", err)
	}

	logger.Info().Msg("watching deployment events (press Ctrl+C to stop)")

	// Wait for context cancellation
	<-ctx.Done()

	// Stop informer
	stopCtx, stopCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer stopCancel()

	if err := inf.Stop(stopCtx); err != nil {
		logger.Error().Err(err).Msg("failed to stop informer")
		return fmt.Errorf("failed to stop informer: %w", err)
	}

	logger.Info().Msg("watch stopped successfully")
	return nil
}

func init() {
	rootCmd.AddCommand(watchCmd)

	// Add flags
	watchCmd.Flags().DurationVar(&watchResync, "resync", 10*time.Minute, "Resync period")
	watchCmd.Flags().IntVar(&watchWorkers, "workers", 2, "Number of event workers")
}
