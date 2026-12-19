package observability

import (
	"git.mkz.me/mycroft/k8s-home/internal/kubehelpers"
)

func NewLokiChart(builder *kubehelpers.Builder) *kubehelpers.Chart {
	namespace := "loki"
	repositoryName := "grafana-community"
	chartName := "loki"
	releaseName := "loki"

	chart := builder.NewChart(namespace)
	chart.NewNamespace(namespace)

	chart.CreateHelmRelease(
		namespace,
		repositoryName,
		chartName,
		releaseName,
		kubehelpers.WithDefaultConfigFile(),
	)

	return chart
}
