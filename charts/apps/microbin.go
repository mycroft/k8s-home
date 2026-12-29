package apps

import (
	"git.mkz.me/mycroft/k8s-home/imports/k8s"
	"git.mkz.me/mycroft/k8s-home/internal/kubehelpers"
	"github.com/aws/jsii-runtime-go"
)

func NewMicrobinChart(builder *kubehelpers.Builder) *kubehelpers.Chart {
	appName := "microbin"
	namespace := appName
	appIngress := "bin.iop.cx"

	appImage := builder.RegisterContainerImage("danielszabo99/microbin")
	appPort := uint(8080)

	chart := builder.NewChart(appName)

	chart.NewNamespace(namespace)
	kubehelpers.CreateSecretStore(chart.Cdk8sChart, namespace)
	kubehelpers.CreateExternalSecret(chart.Cdk8sChart, namespace, "admin")

	labels := map[string]*string{
		"app.kubernetes.io/name": jsii.String(appName),
	}

	env := []*k8s.EnvVar{
		{Name: jsii.String("MICROBIN_LIST_SERVER"), Value: jsii.Sprintf("false")},
		{Name: jsii.String("MICROBIN_ENABLE_BURN_AFTER"), Value: jsii.Sprintf("true")},
		{Name: jsii.String("MICROBIN_GC_DAYS"), Value: jsii.String("0")},
		{Name: jsii.String("MICROBIN_PRIVATE"), Value: jsii.String("true")},
		{Name: jsii.Sprintf("MICROBIN_ENCRYPTION_CLIENT_SIDE"), Value: jsii.String("false")},
		{Name: jsii.Sprintf("MICROBIN_ENCRYPTION_SERVER_SIDE"), Value: jsii.String("true")},
		{Name: jsii.Sprintf("MICROBIN_WIDE"), Value: jsii.String("true")},
		{Name: jsii.String("MICROBIN_PUBLIC_PATH"), Value: jsii.String("https://" + appIngress + "/")},
		{
			Name: jsii.String("MICROBIN_ADMIN_USERNAME"),
			ValueFrom: &k8s.EnvVarSource{
				SecretKeyRef: &k8s.SecretKeySelector{
					Name: jsii.String("admin"),
					Key:  jsii.String("username"),
				},
			},
		},
		{
			Name: jsii.String("MICROBIN_ADMIN_PASSWORD"),
			ValueFrom: &k8s.EnvVarSource{
				SecretKeyRef: &k8s.SecretKeySelector{
					Name: jsii.String("admin"),
					Key:  jsii.String("password"),
				},
			},
		},
	}

	_, svcName := kubehelpers.NewStatefulSet(chart.Cdk8sChart, kubehelpers.StatefulSetConfig{
		Namespace: namespace,
		AppName:   appName,
		AppImage:  appImage,
		AppPort:   appPort,
		Labels:    labels,
		Env:       env,
		// The image runs as uid 65532 since 2.2.0; the volume was written by root.
		FsGroup: 65532,
		Storages: []kubehelpers.StatefulSetVolume{
			{
				Name:        "micro-bin",
				MountPath:   "/app/microbin_data",
				StorageSize: "4Gi",
			},
		},
	})

	kubehelpers.NewAppIngress(
		builder.Context,
		chart.Cdk8sChart,
		labels,
		appName,
		appPort,
		appIngress,
		svcName,
		map[string]string{},
	)

	return chart
}
