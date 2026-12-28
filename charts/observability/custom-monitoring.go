package observability

import (
	"git.mkz.me/mycroft/k8s-home/imports/scrapeconfig_monitoringcoreoscom"
	"git.mkz.me/mycroft/k8s-home/internal/kubehelpers"
)

func NewCustomMonitoring(builder *kubehelpers.Builder) *kubehelpers.Chart {
	namespace := "monitoring"

	chart := builder.NewChart("custom-monitoring")

	// Custom monitors
	kubehelpers.CreateExternalSecret(chart.Cdk8sChart, namespace, "garage-monitoring")

	// Scrape the Garage backup target's metrics endpoint, which is not reachable via a
	// Kubernetes Service since it lives outside the cluster.
	kubehelpers.CreateScrapeConfig(chart, kubehelpers.ScrapeTarget{
		Name:      "garage-monitoring",
		Namespace: namespace,
		Target:    "moonstone.lan.mkz.me:3903",
		BearerToken: &kubehelpers.ScrapeTargetBearerToken{
			SecretName: "garage-monitoring",
			SecretKey:  "metrics_token",
		},
	})

	// Scrape llama-server's metrics endpoint, which is external to the cluster and
	// not backed by a Kubernetes Service with endpoints (ExternalName alias).
	kubehelpers.CreateExternalSecret(chart.Cdk8sChart, namespace, "llama-server-api")
	kubehelpers.CreateScrapeConfig(chart, kubehelpers.ScrapeTarget{
		Name:      "llama-server",
		Namespace: namespace,
		Target:    "llm-api.iop.cx:443",
		Path:      "/llama.cpp/metrics",
		Scheme:    scrapeconfig_monitoringcoreoscom.ScrapeConfigSpecScheme_HTTPS,
		BearerToken: &kubehelpers.ScrapeTargetBearerToken{
			SecretName: "llama-server-api",
			SecretKey:  "token",
		},
	})

	// Scrape moonstone's node-exporter directly, since it isn't backed by a Kubernetes Service.
	kubehelpers.CreateScrapeConfig(chart, kubehelpers.ScrapeTarget{
		Name:      "moonstone-node-exporter",
		Namespace: namespace,
		Target:    "moonstone.lan.mkz.me:9100",
	})

	kubehelpers.CreateScrapeConfig(chart, kubehelpers.ScrapeTarget{
		Name:      "moonstone-zml-smi-node-exporter",
		Namespace: namespace,
		Target:    "moonstone.lan.mkz.me:9101",
	})

	// Scrape glitter's node-exporter directly, since it isn't backed by a Kubernetes Service.
	kubehelpers.CreateScrapeConfig(chart, kubehelpers.ScrapeTarget{
		Name:      "glitter-node-exporter",
		Namespace: namespace,
		Target:    "glitter.lan.mkz.me:9100",
	})

	// Scrape everyday's node-exporter directly, since it isn't backed by a Kubernetes Service.
	kubehelpers.CreateScrapeConfig(chart, kubehelpers.ScrapeTarget{
		Name:      "everyday-node-exporter",
		Namespace: namespace,
		Target:    "everyday.lan.mkz.me:9100",
	})

	// Scrape everyday's Pi-hole metrics exporter directly, since it isn't backed by a
	// Kubernetes Service.
	kubehelpers.CreateScrapeConfig(chart, kubehelpers.ScrapeTarget{
		Name:      "everyday-pihole",
		Namespace: namespace,
		Target:    "everyday.lan.mkz.me:9617",
	})

	// Scrape glandu, the IRC bot on maki, over the tailnet: it listens on loopback only and
	// `tailscale serve` forwards the port to it. The target is maki's tailnet IP because the
	// cluster DNS does not resolve *.ts.net names.
	kubehelpers.CreateScrapeConfig(chart, kubehelpers.ScrapeTarget{
		Name:      "glandu",
		Namespace: namespace,
		Target:    "100.107.114.99:9469",
	})

	return chart
}
