# Temporal

Notes about the deployed temporal in my home-lab.

## Upgrading Temporal

Bump `temporal/temporal` in `versions.yaml`, as for any other chart. A Temporal server refuses to
start when its database schema is older than it expects, so both datastores in
`configs/temporal.yaml` set `manageSchema: true`. The chart then runs the `temporal-schema` Job as
a Helm pre-install/pre-upgrade hook: it applies the pending migrations to `temporal` and
`temporal_visibility` before any server pod is replaced, and does nothing when the schemas are
current. If a migration fails, the upgrade fails and the old pods keep serving.

`createDatabase` stays `false`: the databases and their roles are managed by CloudNativePG (see
[cnpg.md](cnpg.md)).

Temporal supports upgrading one minor server version at a time, so do not skip any.

## When the upgrade fails

A server pod that crash-loops with `sql schema version compatibility check failed` means a
migration did not run. Look at the hook first (it is deleted when it succeeds):

```sh
kubectl get helmrelease -n temporal temporal
kubectl get job -n temporal temporal-schema
kubectl logs -n temporal job/temporal-schema -c manage-schema-default-store
kubectl logs -n temporal job/temporal-schema -c manage-schema-visibility-store
```

Compare the versions recorded in the databases with the ones the server expects:

```sh
kubectl exec -n cnpg postgres-1 -c postgres -- psql -d temporal -Atc 'select curr_version from schema_version'
kubectl exec -n cnpg postgres-1 -c postgres -- psql -d temporal_visibility -Atc 'select curr_version from schema_version'
```

To run the migrations by hand, use the admin-tools pod, which ships the schemas. It must already
run the **new** version (`kubectl get deploy -n temporal temporal-admintools -o wide`). For
`temporal_visibility`:

```sh
kubectl get secret -n temporal postgresql-visibility-cnpg -o json \
  | jq -r '.data.username,.data.password | @base64d' \
  | kubectl exec -i -n temporal deploy/temporal-admintools -- sh -c 'read -r SQL_USER; read -r SQL_PASSWORD; export SQL_USER SQL_PASSWORD; temporal-sql-tool --plugin postgres12 --ep postgres-rw.cnpg -p 5432 --db temporal_visibility update-schema -d /etc/temporal/schema/postgresql/v12/visibility/versioned'
```

For `temporal`, use the `postgresql-cnpg` secret, `--db temporal` and
`/etc/temporal/schema/postgresql/v12/temporal/versioned`.

Flux stops retrying after a failed upgrade. Once the schema is right, reset the release:

```sh
flux reconcile helmrelease temporal -n temporal --reset
```
