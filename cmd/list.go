package cmd

import (
	"fmt"
	"io"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"
	appsv1 "k8s.io/api/apps/v1"

	"github.com/thegostev/go-kubernetes-controllers/internal/types"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "Show Deployment readiness",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newClient()
		if err != nil {
			return err
		}
		deployments, err := client.ListDeployments(cmd.Context(), &types.ListOptions{
			Namespace: namespace, Timeout: config.Timeout,
		})
		if err != nil {
			return err
		}
		return displayDeployments(cmd.OutOrStdout(), deployments)
	},
}

func displayDeployments(out io.Writer, deployments *appsv1.DeploymentList) error {
	if len(deployments.Items) == 0 {
		_, err := fmt.Fprintf(out, "No deployments in %s.\n", namespace)
		return err
	}
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "NAMESPACE\tNAME\tREADY")
	for _, d := range deployments.Items {
		desired := int32(1)
		if d.Spec.Replicas != nil {
			desired = *d.Spec.Replicas
		}
		fmt.Fprintf(w, "%s\t%s\t%d/%d\n", d.Namespace, d.Name, d.Status.ReadyReplicas, desired)
	}
	return w.Flush()
}

func init() {
	rootCmd.AddCommand(listCmd)
	listCmd.Flags().DurationVar(&config.Timeout, "timeout", 30*time.Second, "List request timeout")
}
