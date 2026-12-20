# Notes about authentik

## Setup

Authentik is not using default PostgreSQL user but the admin's as it must create schemas and so on.

## Application setup

There is a default outpost and middleware for it created in this repository.

### Domain-level forward auth (`*.services.mkz.me`)

Admin UIs without their own login (Traefik dashboard, Longhorn, Prometheus, Alertmanager, karma,
Temporal) share one domain-level forward-auth provider, which replaced `traefik-forward-auth` (#2133).
It is configured by hand in Authentik:

- Provider: "Forward auth for services.mkz.me", proxy provider, mode **Forward auth (domain level)**,
  authentication URL `https://auth.services.mkz.me`, cookie domain `services.mkz.me`
- Application: "Homelab services", bound to the admin group. Without a binding, every Authentik user
  gets in
- Outpost: "Outpost for Homelab Services", type Proxy, Local Kubernetes integration

The outpost's Kubernetes integration creates, in the `authentik` namespace, the
`ak-outpost-outpost-for-homelab-services` Deployment, Service and Traefik Middleware, plus an
Ingress sending `auth.services.mkz.me/outpost.goauthentik.io` to that outpost. The login callback
goes through that Ingress, so do not delete it. The outpost name sets all of these object names, so
renaming the outpost renames the middleware the charts reference.

To protect another `*.services.mkz.me` host, add the middleware to its ingress:

```yaml
traefik.ingress.kubernetes.io/router.middlewares: authentik-ak-outpost-outpost-for-homelab-services@kubernetescrd
```

or, in an `IngressRoute`, `{name: ak-outpost-outpost-for-homelab-services, namespace: authentik}`
(see `charts/storage/longhorn.go`).

If Authentik is down, these UIs are unreachable: use `kubectl port-forward` to reach them.

### Complete app setup:

Setting up Authentik:

- Create an Outpost Integration
  - Name: Local Kubernetes Outpost Integration
  - Local

- Create a new Provider:
  - Name: Forward Auth for Bookstack
  - Authn flow: default-authentification-flow
  - Authz flow: default-provider-authorization-explicit-consent
  - Forward auth (single app)
  - External host: https://bookstack.services.mkz.me/

- Create an application:
  - Name: Bookstack
  - slug: bookstack
  - Provider: Forward Auth for Bookstack
  - Policy engine mode: any

- Create an outpost:
  - Name: Outpost for Bookstack
  - Type: Proxy
  - Integration: Local Kubernetes Outpost Integration
  - Apps: Bookstack

- Create an IngressRoute matching the newly created service:

```
apiVersion: traefik.containo.us/v1alpha1
kind: IngressRoute
metadata:
  name: bookstack
spec:
  routes:
  - kind: Rule
    match: "Host(`bookstack.services.mkz.me`)"
    middlewares:
    - name: ak-outpost-outpost-for-bookstack
      namespace: authentik
    priority: 10
    services:
    - name: bookstack-svc-c8e87854
      port: http
  tls:
    secretName: secret-tls-www
```

If you want to use default outpost, just use `authentik` middleware in `authentik` namespace.

## Misc

To enforce MFA:
- Edit the default `default-authentication-mfa-validation stage and set the Not configured action to Force the user to configure an authenticator and select a configuration stage for the device type you want (for example default-authenticator-totp-setup)