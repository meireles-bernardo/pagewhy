# pagewhy

pagewhy explains why a Kubernetes alert fired. It takes an Alertmanager alert, reads the cluster, Prometheus and Loki, and writes a short report: the likely cause, the evidence behind it and the next step.

It only reads. It never changes the cluster.

## Try it without a cluster

```sh
go run ./cmd/pagewhy eval
```

This scores the built-in rules on 11 incidents in `scenarios/`:

```
rules: 8 correct, 1 missed, 2 wrong, of 11
```

To score a model on the same incidents:

```sh
ANTHROPIC_API_KEY=... go run ./cmd/pagewhy eval -by claude
```

No model result is published here yet.

## Use it on a cluster

```sh
kubectl proxy &
go run ./cmd/pagewhy investigate -prometheus http://localhost:9090 -loki http://localhost:3100 < alert.json
```

`alert.json` is the payload that Alertmanager sends to a webhook. Add `-by claude` to use a model instead of the rules. To run it with a service account, `deploy/rbac.yaml` has the only permissions it needs.

## How it works

1. **Parse** the alert and take its namespace and pod.
2. **Collect** evidence from every source at the same time. A source that fails is listed in the report and does not stop the others.
3. **Redact** secrets, before anything leaves the process.
4. **Diagnose** with rules or a model. Both choose from the same seven causes.
5. **Check** the answer. A cause with no evidence, or with evidence that does not exist, becomes `unknown`.
6. **Report** in Markdown.

The reasons behind these choices are in [docs/decisions.md](docs/decisions.md).

## Limits

- The incidents are written by hand. They test reasoning, not the noise of a real cluster.
- It looks at one pod. It does not follow a failure across services.
- Redaction uses patterns and can miss a secret. Read [docs/decisions.md](docs/decisions.md#3-secrets) before sending real logs to a model.

## Development

```sh
go vet ./... && go test -race ./...
```

There are no dependencies outside the Go standard library. The code was written with AI assistance.
