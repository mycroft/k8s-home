package observability

import (
	"git.mkz.me/mycroft/k8s-home/internal/kubehelpers"
)

// NewGrafanaHelmRepositoryChart declares Grafana's two Helm repositories.
// grafana-community took over most of Grafana's open source charts (tempo,
// loki, grafana, grafana-mcp); grafana still publishes alloy, and its loki
// chart became the Grafana Enterprise Logs one.
func NewGrafanaHelmRepositoryChart(builder *kubehelpers.Builder) *kubehelpers.Chart {
	chart := builder.NewChart("grafana-helm-repository")

	chart.CreateHelmRepository(
		"grafana",
		"https://grafana.github.io/helm-charts",
	)

	chart.CreateHelmRepository(
		"grafana-community",
		"https://grafana-community.github.io/helm-charts",
	)

	return chart
}
