# Go Operator Application

This is a Kubernetes operator written with [Capstan](https://capstan-operator.github.io/) (`github.com/capstan-operator/capstan`).

## Project Layout

- `bootstrap/app.go`: `bootstrap.Options()`, the whole operator as data: name, group, resources, conversions, services, controllers, commands, schedule. `make:resource` adds each kind to `Resources`, and `make:version` adds each conversion to `Conversions`.
- `api/<version>/`: resource types, `Rules()`, `groupversion.go`, conversion functions. Written by `make:resource`, `make:settings` and `make:version`.
- `controllers/controllers.go`: the list of controllers and webhooks. `controllers/<kind>/`: the reconcile, its webhooks and the objects it builds.
- `services/`: `Services`, built in `services.New` and read with `services.From(ctx)`.
- `commands/`: console commands (`commands.All`) and the schedule.
- `tests/`: `tests.New(t)`, `tests/factory/` and `tests/feature/`.
- `deploy/`: CRDs, RBAC and webhook configurations written by `capstan build`. Never edit by hand.

## Commands

- Run tests: `capstan test`. Narrow it with `--filter <regexp>` or a package path, add `--coverage` or `--parallel <n>`, and pass `go test` flags after `--`, such as `capstan test ./... -- -race -count=1`. `go test ./...` still works.
- Add a resource: `capstan make:resource Postgres --group=db.acme.io --short=pg`
- Add settings an admin edits live: `capstan make:settings PostgresSettings`
- Add an API version: `capstan make:version v2 Postgres`
- Write manifests: `capstan build --out=deploy`. It prints each file it created, updated or removed, or `deploy is up to date`. `deploy/` is gitignored in this starter, so run it after every change. For a project that commits `deploy/`, `--check` writes nothing and fails when `deploy/` is stale. It stops with an error on a breaking API change against the files already in `deploy/`.
- Rewrite stored objects after a new version: `capstan migrate`
- Run the operator: `capstan run`. List commands: `capstan --help`.
- Create the local cluster once: `kind create cluster --name <project> --config kind.yaml --kubeconfig bin/kubeconfig`
- Develop against a cluster: `KUBECONFIG=bin/kubeconfig capstan dev` installs the CRDs and rebuilds on change. It never creates or deletes a cluster. Flags: `--kubeconfig`, `--context`, `--yes` (skip the question for a non-local cluster), `--metrics-port` (8080), `--health-port` (0, off), `--debug-port` (a free port, used by `capstan explain`), `--webhook-port` (9443, 0 turns it off; a project with webhooks gets them on a kind cluster only, and on another cluster the CLI prints `webhooks: off, <context> is not a kind cluster`). Ctrl-C stops the operator.
- Try an object: `capstan apply <Kind> <name> --set field=value`. It checks the rules of the kind, applies the object and waits for `Ready`. It saves the object in `bin/apis`. Add `--save samples` for one to commit. Never write YAML by hand and run `kubectl apply -f` on it. `capstan apply` with no argument asks for the fields.
- Find out why an object is not ready: run `capstan explain <kind>/<name>` first, before you read logs or code. It prints what the last reconcile read, applied and pruned, how `Ready` was computed, the errors and the next requeue. Use `-n <namespace>`, or `-o json` for the raw trace. Under `capstan dev` it asks the local operator. Otherwise it port-forwards to the leader pod.
- Use `go run . <command>` when the `capstan` CLI is not installed.
- Fix and format Go: `capstan fmt`. It runs `go fix ./...`, `golangci-lint run --fix`, `golangci-lint fmt` and `golangci-lint run`, and lists the findings left. It follows `.golangci.yml`, whose default linters include `go vet`. `capstan fmt --check` writes nothing and exits 1 when anything would change. Without `golangci-lint` on `PATH` it runs only `go fix` and `gofmt`: then also run `go vet ./...`.
- CI runs `go mod tidy -diff`, `gofmt -l`, `go vet ./...`, `go test ./...`, `go fix -diff ./...` and `golangci-lint` v2.16.0. Run `capstan fmt` and `capstan test` before you push.

## Conventions

- An object that is not ready: run `capstan explain <kind>/<name>` before you change code.
- Check the installed framework docs first. Never guess operator APIs from kubebuilder or controller-runtime. Use the `writing-operators` skill to find the docs for the installed version.
- A handler is a plain function. The kind comes from its signature: `func Reconcile(r *operator.Request, pg *v1.Postgres) *operator.Result`.
- Reads come from the informer cache. Writes leave only through the returned `*operator.Result`. Never call the client to write.
- Field rules and CEL live in `Rules()` with `schema.For`. No `+kubebuilder:` markers. Doc comments on fields become CRD descriptions.
- Do not edit generated files in `deploy/`. Run `capstan build` instead.
- Check sibling files before adding code and match their patterns. Keep one folder per kind under `controllers/`.
- Write direct, idiomatic Go with clear domain names. No comments that narrate what the code does.
- Test behavior, not the framework. Test reconciles with `operatortest.Reconcile` and the journey with `tests.New(t)`.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-operators`: Finding the installed framework docs, resources, `Rules()`, reconcile, `Result`, services and settings.
- `testing-operators`: `operatortest`, factories, reconcile tests, cluster tests and fluent assertions.
- `webhooks-and-versions`: `Validate` and `Mutate` webhooks, their operations (`OnCreate`, `OnUpdate`, `OnDelete`), the requester, webhooks on built-in kinds, `make:version`, conversion and `migrate`.
- `upgrading-go-operator`: Upgrading the `github.com/capstan-operator/capstan` module, applying its upgrade notes and refreshing these skills from the starter.
