package charts

import (
	"context"

	charts_apps "git.mkz.me/mycroft/k8s-home/charts/apps"
	charts_infra "git.mkz.me/mycroft/k8s-home/charts/infra"
	charts_observability "git.mkz.me/mycroft/k8s-home/charts/observability"
	charts_security "git.mkz.me/mycroft/k8s-home/charts/security"
	charts_storage "git.mkz.me/mycroft/k8s-home/charts/storage"
	"git.mkz.me/mycroft/k8s-home/internal/kubehelpers"
)

func HomelabBuildApp(ctx context.Context, versionsFile string) *kubehelpers.Builder {
	builder := kubehelpers.NewBuilder(ctx, versionsFile)

	charts := [](func(*kubehelpers.Builder) *kubehelpers.Chart){
		// security charts
		charts_security.NewCertManagerChart,
		charts_security.NewSealedSecretsChart,
		charts_security.NewVaultChart,
		charts_security.NewExternalSecretsChart,
		charts_security.NewDexIdpChart,
		charts_security.NewAuthentikChart,
		charts_security.NewHarborScannerTrivy,
		charts_security.NewTrivyChart,
		charts_security.NewTrivyOperatorDashboardChart,
		charts_security.NewDependencyTrackChart,
		charts_security.NewK8sHomeSBOMChart,
		// charts_security.NewFalcoChart,
		// charts_security.NewKyvernoChart

		// storage charts
		charts_storage.NewLonghornChart,
		// charts_storage.NewMinioOperator,
		// charts_storage.NewMinio,
		// charts_storage.NewScyllaOperatorChart,
		// charts_storage.NewScyllaChart,
		charts_storage.NewNATSChart,
		// charts_storage.NewMariaDBOperator,
		// charts_storage.NewMariaDBChart,
		charts_storage.NewGarage,
		charts_storage.NewMoonstoneGarageChart,
		// charts_storage.NewOpenSearchChart,
		charts_storage.NewCNPGOperator,
		charts_storage.NewCNPGCluster,

		// misc infra charts
		charts_infra.NewFluxCDChart,
		charts_infra.NewHomelabOCIHelmRepositoryChart,
		charts_infra.NewFluxCDUIChart,
		// charts_infra.NewCapacitorChart,
		charts_infra.NewVeleroChart,
		// charts_infra.NewLinkerdChart,
		charts_infra.NewTemporalChart,
		charts_infra.NewTraefikChart,
		charts_infra.NewTailscaleChart,
		charts_infra.NewSandboxRuntimesChart,

		// observability
		charts_observability.NewGrafanaHelmRepositoryChart,
		charts_observability.NewKubePrometheusStackChart,
		charts_observability.NewCustomMonitoring,
		charts_observability.NewBlackboxExporterChart,
		charts_observability.NewLokiChart,
		charts_observability.NewTempoChart,
		charts_observability.NewKarmaChart,
		charts_observability.NewAlloyChart,
		charts_observability.NewSmokepingProberChart,
		// charts_observability.NewJaegerChart

		// apps
		charts_apps.NewAgentNexusChart,
		charts_apps.NewAINexusChart,
		charts_apps.NewAINexusSandboxesChart,
		charts_apps.NewAtuinChart,
		charts_apps.NewAtuinAIChart,
		// charts_apps.NewBookstackChart,
		charts_apps.NewCalibreWebChart,
		charts_apps.NewCyberchefChart,
		// charts_apps.NewEmojivotoChart,
		charts_apps.NewExcalidrawChart,
		charts_apps.NewFluxOperatorMCPChart,
		charts_apps.NewFreshRSS,
		charts_apps.NewHeyChart,
		charts_apps.NewHoarderChart,
		charts_apps.NewHomeAssistantChart,
		charts_apps.NewHomepageChart,
		charts_apps.NewKubernetesMCPServerChart,
		charts_apps.NewLinkdingChart,
		charts_apps.NewLiteLLMChart,
		charts_apps.NewMCPGrafanaChart,
		charts_apps.NewMemoryMCPChart,
		charts_apps.NewMemosChart,
		charts_apps.NewMicrobinChart,
		charts_apps.NewOpengistChart,
		charts_apps.NewOutlineChart,
		charts_apps.NewPaperlessNGXChart,
		charts_apps.NewPrivatebinChart,
		// charts_apps.NewRedmineChart,
		charts_apps.NewReviewsChart,
		charts_apps.NewRssToBlueskyChart,
		charts_apps.NewSearxngChart,
		charts_apps.NewSendChart,
		// charts_apps.NewSnippetBoxChart,
		charts_apps.NewUrlsChart,
		charts_apps.NewVaultWardenChart,
		charts_apps.NewVikunjaChart,
		// charts_apps.NewWikiJsChart,
		charts_apps.NewYopassChart,
		// charts_apps.NewHeimdallChart,
		charts_apps.NewOpenWebuiChart,
		charts_apps.NewZiplineChart,
		charts_apps.NewZulipChart,
		charts_apps.NewUselessChart,
		charts_apps.NewRootMeChart,

		// redirections
		charts_apps.NewLlamaChart,
		charts_apps.NewMusicAssistantChart,
	}

	for _, chartCallback := range charts {
		builder.BuildChart(chartCallback)
	}

	return builder
}
