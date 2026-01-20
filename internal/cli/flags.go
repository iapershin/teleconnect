package cli

import "github.com/spf13/cobra"

type flagValues struct {
	kubeconfigPath string
	namespace      string
	cluster        string
	alsoProxy      string
}

func newFlagValues() *flagValues {
	return &flagValues{}
}

func (f *flagValues) parse(rootCmd *cobra.Command) {
	rootCmd.PersistentFlags().StringVarP(
		&f.kubeconfigPath, "kubeconfig", "k", "", "Path to the kubeconfig file (default: $KUBECONFIG or ~/.kube/config)",
	)
	rootCmd.PersistentFlags().StringVarP(
		&f.namespace, "namespace", "n", "", "Namespace (current context from kubeconfig by default)",
	)
	rootCmd.PersistentFlags().StringVarP(
		&f.cluster, "cluster", "c", "", "Cluster name (current context from kubeconfig by default)",
	)
	rootCmd.PersistentFlags().StringVarP(
		&f.alsoProxy, "also-proxy", "", "", "Also proxy CIDR",
	)
}
