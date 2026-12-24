package apps

import (
	"git.mkz.me/mycroft/k8s-home/internal/kubehelpers"
)

// NewMemoryMCPChart deploys memory-mcp
// (https://git.mkz.me/mycroft/memory-mcp), an MCP server that gives AI agents
// a shared long-term memory, from its Helm chart, whose default values fit.
//
// It serves https://memory-mcp.merino-tiaki.ts.net/mcp on the tailnet only:
// API keys are the only protection of the memories. They live in the
// memory_mcp database on the CNPG cluster (charts/storage/cnpg-cluster.go),
// whose credentials the chart reads from
// secret/namespaces/memory-mcp/postgresql.
//
// It needs one secret, created by hand in Vault at
// secret/namespaces/memory-mcp/memory-mcp, with one key, MEMORY_MCP_API_KEYS:
// the name:sha256 entries printed by `memory-mcp key generate <name>`,
// separated by commas. The server reads it when it starts: restart it after a
// change.
func NewMemoryMCPChart(builder *kubehelpers.Builder) *kubehelpers.Chart {
	namespace := "memory-mcp"
	repositoryName := "homelab-oci" // declared by NewHomelabOCIHelmRepositoryChart
	chartName := "memory-mcp"
	releaseName := "memory-mcp"

	chart := builder.NewChart(namespace)
	chart.NewNamespace(namespace)

	kubehelpers.CreateSecretStore(chart.Cdk8sChart, namespace)
	kubehelpers.CreateExternalSecret(chart.Cdk8sChart, namespace, "memory-mcp")
	kubehelpers.CreateExternalSecret(chart.Cdk8sChart, namespace, "postgresql")

	chart.CreateHelmRelease(
		namespace,
		repositoryName,
		chartName,
		releaseName,
	)

	// The chart names its Service after the release.
	chart.NewTailscaleIngress(releaseName, releaseName, 8080)

	return chart
}
