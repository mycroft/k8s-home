package infra

import (
	"git.mkz.me/mycroft/k8s-home/imports/certificates_certmanagerio"
	"git.mkz.me/mycroft/k8s-home/imports/traefikio"
	"git.mkz.me/mycroft/k8s-home/internal/kubehelpers"
	"github.com/aws/jsii-runtime-go"
	"github.com/cdk8s-team/cdk8s-core-go/cdk8s/v2"
)

func NewTraefikChart(builder *kubehelpers.Builder) *kubehelpers.Chart {
	namespace := "kube-system"
	ingressHost := "traefik.services.mkz.me"
	secretName := "secret-tls-www"

	chart := builder.NewChart("traefik")

	certificates_certmanagerio.NewCertificate(
		chart.Cdk8sChart,
		jsii.String("traefik-dashboard-cert"),
		&certificates_certmanagerio.CertificateProps{
			Metadata: &cdk8s.ApiObjectMetadata{
				Namespace: jsii.String(namespace),
			},
			Spec: &certificates_certmanagerio.CertificateSpec{
				SecretName: jsii.String(secretName),
				DnsNames: &[]*string{
					jsii.String(ingressHost),
				},
				IssuerRef: &certificates_certmanagerio.CertificateSpecIssuerRef{
					Name: jsii.String("letsencrypt-prod"),
					Kind: jsii.String("ClusterIssuer"),
				},
			},
		},
	)

	redirectMiddleware := traefikio.NewMiddleware(
		chart.Cdk8sChart,
		jsii.String("traefik-dashboard-redirect"),
		&traefikio.MiddlewareProps{
			Metadata: &cdk8s.ApiObjectMetadata{
				Name:      jsii.String("traefik-dashboard-redirect"),
				Namespace: jsii.String(namespace),
			},
			Spec: &traefikio.MiddlewareSpec{
				RedirectRegex: &traefikio.MiddlewareSpecRedirectRegex{
					Regex:       jsii.String("^(https?://[^/]+)/$"),
					Replacement: jsii.String("${1}/dashboard/"),
				},
			},
		},
	)

	traefikio.NewIngressRoute(
		chart.Cdk8sChart,
		jsii.String("traefik-dashboard"),
		&traefikio.IngressRouteProps{
			Metadata: &cdk8s.ApiObjectMetadata{
				Name:      jsii.String("traefik-dashboard"),
				Namespace: jsii.String(namespace),
			},
			Spec: &traefikio.IngressRouteSpec{
				Routes: &[]*traefikio.IngressRouteSpecRoutes{
					{
						Match: jsii.String("Host(`" + ingressHost + "`) && (PathPrefix(`/api`) || PathPrefix(`/dashboard`))"),
						Kind:  traefikio.IngressRouteSpecRoutesKind_RULE,
						Services: &[]*traefikio.IngressRouteSpecRoutesServices{
							{
								Name: jsii.String("api@internal"),
								Kind: traefikio.IngressRouteSpecRoutesServicesKind_TRAEFIK_SERVICE,
							},
						},
						Middlewares: &[]*traefikio.IngressRouteSpecRoutesMiddlewares{
							{
								Name: jsii.String("authentik-ak-outpost-outpost-for-homelab-services@kubernetescrd"),
							},
						},
					},
					// Bare host: send to the dashboard, which then goes through forward-auth.
					// The service is never reached, the middleware answers with the redirect.
					{
						Match: jsii.String("Host(`" + ingressHost + "`) && Path(`/`)"),
						Kind:  traefikio.IngressRouteSpecRoutesKind_RULE,
						Services: &[]*traefikio.IngressRouteSpecRoutesServices{
							{
								Name: jsii.String("api@internal"),
								Kind: traefikio.IngressRouteSpecRoutesServicesKind_TRAEFIK_SERVICE,
							},
						},
						Middlewares: &[]*traefikio.IngressRouteSpecRoutesMiddlewares{
							{
								Name: redirectMiddleware.Name(),
							},
						},
					},
				},
				Tls: &traefikio.IngressRouteSpecTls{
					SecretName: jsii.String(secretName),
				},
			},
		},
	)

	return chart
}
