package apps

import (
	"git.mkz.me/mycroft/k8s-home/imports/k8s"
	"git.mkz.me/mycroft/k8s-home/internal/kubehelpers"
	"github.com/aws/jsii-runtime-go"
)

const aiNexusSandboxNamespace = "ai-nexus-sandboxes"

// NewAINexusSandboxesChart declares the namespace where ai-nexus creates a
// Job per change pass, under the kata or gvisor RuntimeClass (ADR-0022 of
// ai-nexus). They run an agent and whatever code it writes, so the namespace
// holds nothing else: no secret but each Job's pass token, which ai-nexus
// creates with it. ai-nexus's Helm chart adds the Role for that.
func NewAINexusSandboxesChart(builder *kubehelpers.Builder) *kubehelpers.Chart {
	chart := builder.NewChart(aiNexusSandboxNamespace)
	chart.NewNamespace(aiNexusSandboxNamespace)

	// Every pod of the namespace, whatever its labels: closed to connections
	// in, and out to what ai-nexus's runners reach.
	k8s.NewKubeNetworkPolicy(
		chart.Cdk8sChart,
		jsii.String("sandboxes"),
		&k8s.KubeNetworkPolicyProps{
			Metadata: &k8s.ObjectMeta{
				Name:      jsii.String("sandboxes"),
				Namespace: jsii.String(aiNexusSandboxNamespace),
			},
			Spec: &k8s.NetworkPolicySpec{
				PodSelector: &k8s.LabelSelector{},
				PolicyTypes: &[]*string{
					jsii.String("Ingress"),
					jsii.String("Egress"),
				},
				Egress: aiNexusRunnerEgress("ai-nexus", namespaceNamed("ai-nexus")),
			},
		},
	)

	return chart
}

// aiNexusSandboxPeer selects the sandboxes, from ai-nexus's namespace.
func aiNexusSandboxPeer() *k8s.NetworkPolicyPeer {
	return &k8s.NetworkPolicyPeer{
		NamespaceSelector: namespaceNamed(aiNexusSandboxNamespace),
		PodSelector: &k8s.LabelSelector{
			MatchLabels: &map[string]*string{"app.kubernetes.io/component": jsii.String("sandbox")},
		},
	}
}

func namespaceNamed(name string) *k8s.LabelSelector {
	return &k8s.LabelSelector{
		MatchLabels: &map[string]*string{"kubernetes.io/metadata.name": jsii.String(name)},
	}
}
