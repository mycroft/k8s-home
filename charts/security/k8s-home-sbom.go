package security

import (
	"git.mkz.me/mycroft/k8s-home/internal/kubehelpers"
)

// NewK8sHomeSBOMChart deploys k8s-home-sbom
// (https://git.mkz.me/mycroft/k8s-home-sbom): a daily CronJob that scans the
// images running on the cluster with syft and uploads their SBOMs to
// Dependency-Track (charts/security/dependency-track.go), then deactivates
// the projects whose image no longer runs. Values are in
// configs/k8s-home-sbom.yaml.
//
// It needs one secret, created by hand in Vault at
// secret/namespaces/k8s-home-sbom/dependency-track-api-key, with one key,
// api-key: the API key of a Dependency-Track team holding BOM_UPLOAD,
// PROJECT_CREATION_UPLOAD, VIEW_PORTFOLIO and PORTFOLIO_MANAGEMENT_UPDATE.
func NewK8sHomeSBOMChart(builder *kubehelpers.Builder) *kubehelpers.Chart {
	namespace := "k8s-home-sbom"
	repositoryName := "homelab-oci"
	chartName := "k8s-home-sbom"
	releaseName := "k8s-home-sbom"

	chart := builder.NewChart(namespace)
	chart.NewNamespace(namespace)

	kubehelpers.CreateSecretStore(chart.Cdk8sChart, namespace)
	kubehelpers.CreateExternalSecret(chart.Cdk8sChart, namespace, "dependency-track-api-key")

	// repositoryName is declared by NewHomelabOCIHelmRepositoryChart.
	chart.CreateHelmRelease(
		namespace,
		repositoryName,
		chartName,
		releaseName,
		kubehelpers.WithDefaultConfigFile(),
	)

	return chart
}
