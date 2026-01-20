package cli

import (
	"context"

	"github.com/spf13/cobra"
)

const (
	cmdTeleconnect      = "teleconnect"
	cmdTeleconnectShort = "Establish a Telepresence connection"
	cmdTeleconnectLong  = `Establish a Telepresence connection to a specified Kubernetes namespace.
If no namespace is specified, the current context's namespace from kubeconfig is used.
Optionally, you can switch kubectl contexts based on a provided suffix.`
)

func Execute(ctx context.Context) error {
	flags := newFlagValues()
	var rootCmd = &cobra.Command{
		Use:   cmdTeleconnect,
		Short: cmdTeleconnectShort,
		Long:  cmdTeleconnectLong,
		RunE: func(cmd *cobra.Command, args []string) error {
			return ConnectCmd(ctx, ConnectCmdOptions{
				KubeconfigPath: flags.kubeconfigPath,
				Namespace:      flags.namespace,
				Cluster:        flags.cluster,
				AlsoProxy:      flags.alsoProxy,
			})
		},
	}

	flags.parse(rootCmd)

	rootCmd.SilenceUsage = true
	rootCmd.SilenceErrors = true

	if err := rootCmd.ExecuteContext(ctx); err != nil {
		return err
	}

	return nil
}
