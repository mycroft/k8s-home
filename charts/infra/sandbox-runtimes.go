package infra

import (
	"git.mkz.me/mycroft/k8s-home/imports/k8s"
	"git.mkz.me/mycroft/k8s-home/internal/kubehelpers"
	"github.com/aws/jsii-runtime-go"
)

// NewSandboxRuntimesChart declares the RuntimeClasses for pods that run code
// nobody reviewed, such as ai-nexus's sandboxes (ADR-0022 of ai-nexus):
// gvisor answers their system calls in a user-space kernel, and kata runs
// them in a light VM. Both runtimes are installed on the nodes by hand, and
// added to k3s's containerd under the handlers named here. A pod scheduled on
// a node without them does not start.
func NewSandboxRuntimesChart(builder *kubehelpers.Builder) *kubehelpers.Chart {
	chart := builder.NewChart("sandbox-runtimes")

	k8s.NewKubeRuntimeClass(
		chart.Cdk8sChart,
		jsii.String("gvisor"),
		&k8s.KubeRuntimeClassProps{
			Metadata: &k8s.ObjectMeta{Name: jsii.String("gvisor")},
			Handler:  jsii.String("runsc"),
		},
	)

	k8s.NewKubeRuntimeClass(
		chart.Cdk8sChart,
		jsii.String("kata"),
		&k8s.KubeRuntimeClassProps{
			Metadata: &k8s.ObjectMeta{Name: jsii.String("kata")},
			Handler:  jsii.String("kata"),
			// What the VM costs beyond its containers' limits, as Kata's own
			// chart sets it for QEMU.
			Overhead: &k8s.Overhead{
				PodFixed: &map[string]k8s.Quantity{
					"cpu":    k8s.Quantity_FromString(jsii.String("250m")),
					"memory": k8s.Quantity_FromString(jsii.String("320Mi")),
				},
			},
		},
	)

	return chart
}
