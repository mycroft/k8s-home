package security

import (
	"git.mkz.me/mycroft/k8s-home/internal/kubehelpers"
)

// NewDependencyTrackChart deploys OWASP Dependency-Track
// (https://dependencytrack.org), which ingests CycloneDX SBOMs and tracks the
// known vulnerabilities of the components they list, from its upstream Helm
// chart. Values are in configs/dependency-track.yaml.
//
// It needs two secrets, both synced from Vault:
//
//   - postgresql: the dependency_track database on the CNPG cluster
//     (charts/storage/cnpg-cluster.go), pushed by that chart to
//     secret/namespaces/dependency-track/postgresql.
//   - dependency-track: created by hand at
//     secret/namespaces/dependency-track/dependency-track, with one key, kek:
//     the key encrypting the secrets Dependency-Track stores in its database
//     (API keys of analyzers, notification credentials), a base64-encoded
//     32-byte AES key (`openssl rand -base64 32`). Losing it makes those
//     secrets unreadable, so it is never regenerated.
func NewDependencyTrackChart(builder *kubehelpers.Builder) *kubehelpers.Chart {
	namespace := "dependency-track"
	repositoryName := "dependency-track"
	chartName := "dependency-track"
	releaseName := "dependency-track"

	chart := builder.NewChart(namespace)
	chart.NewNamespace(namespace)

	kubehelpers.CreateSecretStore(chart.Cdk8sChart, namespace)
	kubehelpers.CreateExternalSecret(chart.Cdk8sChart, namespace, "postgresql")
	kubehelpers.CreateExternalSecret(chart.Cdk8sChart, namespace, "dependency-track")

	chart.CreateHelmRepository(
		repositoryName,
		"https://dependencytrack.github.io/helm-charts",
	)

	chart.CreateHelmRelease(
		namespace,
		repositoryName,
		chartName,
		releaseName,
		kubehelpers.WithDefaultConfigFile(),
		// The api-server migrates the schema before it reports ready; the
		// chart's startup probe allows it 30 minutes, the HelmRelease's
		// default 5 would fail a slow first install or upgrade.
		kubehelpers.WithTimeout("30m0s"),
	)

	return chart
}
