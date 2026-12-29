package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/thegostev/go-kubernetes-controllers/internal/types"
)

var frontendPageCmd = &cobra.Command{
	Use:   "frontendpage",
	Short: "Inspect the optional FrontendPage example",
}

var listFrontendPageCmd = &cobra.Command{
	Use:   "list",
	Short: "List FrontendPage resources",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		pages, err := client.ListFrontendPages(cmd.Context(), &types.ListOptions{
			Namespace: namespace, Timeout: config.Timeout,
		})
		if err != nil {
			return err
		}
		out := cmd.OutOrStdout()
		if _, err := fmt.Fprintf(out, "Found %d FrontendPage(s) in %s\n", len(pages.Items), namespace); err != nil {
			return err
		}
		for _, page := range pages.Items {
			if _, err := fmt.Fprintf(out, "%s\t%s\t%d components\t%s\n", page.Name, page.Spec.Title, len(page.Spec.Components), page.Status.Phase); err != nil {
				return err
			}
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(frontendPageCmd)
	frontendPageCmd.AddCommand(listFrontendPageCmd)
	listFrontendPageCmd.Flags().DurationVar(&config.Timeout, "timeout", 30*time.Second, "List request timeout")
}
