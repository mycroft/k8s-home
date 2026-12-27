# Patched CRDs

Local copies of upstream CRD schemas used by `cdk8s.yaml` imports, with changes
applied so jsii accepts them at `mise run import` time. Each file records what
was changed and why; when bumping a version, re-apply the patches to the new
upstream file.

## external-secrets-v3.0.0-secretstore.yaml

Upstream: https://github.com/external-secrets/external-secrets v3.0.0,
`config/crds/bases/external-secrets.io_secretstores.yaml` (fetched verbatim,
then patched).

Change: removed the `getByTitleFallback` property (type `boolean`) from the
keepersecurity provider's properties. jsii rejects it with `JSII5000` —
property names shaped like `getXxx` conflict with Java property getters — so
the unpatched CRD fails `cdk8s import`. The field was introduced upstream in
[#6163](https://github.com/external-secrets/external-secrets/pull/6163)
(2026-04-16) and is present in every release from v2.4.0 through v3.0.0 and
`main` as of this writing; v2.3.0 is the last release without it. Nothing in
`charts/` uses the keepersecurity provider, so dropping the field is safe.

If a chart ever needs keepersecurity's title-fallback behaviour, rename the
property in this file instead of removing it (e.g. `titleFallback`) and note
the divergence here.

## longhorn-v1.13.1-crds.yaml

Upstream: https://github.com/longhorn/longhorn v1.13.1,
`chart/templates/crds.yaml`. That file is a Helm template (its metadata labels
come from the `longhorn.labels` helper), so it is rendered with
`helm template longhorn <chart> --show-only templates/crds.yaml` using default
values (release name `longhorn`), helm's `---`/`# Source:` header stripped.
No further patching: no jsii-incompatible field names (the `isXxx` booleans are
fine, only `getXxx`/`setXxx` conflict). 28 CRDs, up from 22 in the v1.9.0 file
this replaces. Bump by re-fetching the chart at the new tag, re-rendering, and
re-checking for `get`/`set`-prefixed properties.