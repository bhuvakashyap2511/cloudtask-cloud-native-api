# CloudTask – Cloud-native REST API (portfolio project)

A small Go service built to demonstrate REST API design, containerisation, Kubernetes deployment configuration, health checks, basic observability, testing and CI. It is a learning/portfolio project, not a production-ready task platform.

## Architecture

```text
Client -> Kubernetes Service -> 2 x CloudTask API Pods
                                  |-- /api/v1/tasks (CRUD)
                                  |-- /healthz and /readyz
                                  |-- /metrics
                                  |-- JSON structured request logs
```

The current store is in-memory. Data is lost when the process restarts and replicas do not share state. A production extension should add PostgreSQL, migrations, context-aware repository interfaces, authentication, rate limiting, distributed tracing and external metrics collection.

## Run locally

Requirements: Go 1.22+ or Docker with Compose.

```bash
gofmt -w .
go test -race ./...
go run ./cmd/api
```

Or:

```bash
docker compose up --build
```

The API listens on `http://localhost:8080`.

## API examples

Create a task:

```bash
curl -i -X POST http://localhost:8080/api/v1/tasks \
  -H 'Content-Type: application/json' \
  -d '{"title":"Learn Kubernetes"}'
```

List tasks:

```bash
curl http://localhost:8080/api/v1/tasks
```

Get one task (replace `1` with the returned ID):

```bash
curl http://localhost:8080/api/v1/tasks/1
```

Update:

```bash
curl -i -X PUT http://localhost:8080/api/v1/tasks/1 \
  -H 'Content-Type: application/json' \
  -d '{"title":"Practise Go REST APIs","done":true}'
```

Delete:

```bash
curl -i -X DELETE http://localhost:8080/api/v1/tasks/1
```

Health and metrics:

```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz
curl http://localhost:8080/metrics
```

## Kubernetes

Build and load/push the image to a registry accessible by your cluster, then replace `cloudtask-api:latest` in `deploy/kubernetes/deployment.yaml` with the image reference. Apply:

```bash
kubectl apply -f deploy/kubernetes/deployment.yaml
kubectl get pods,svc
kubectl port-forward svc/cloudtask-api 8080:80
```

In a local cluster, build the image using the cluster's image workflow (for example, `kind load docker-image cloudtask-api:latest` for kind).

## CI

GitHub Actions runs formatting checks, race-enabled tests and a build on pushes and pull requests.

## Engineering decisions and limitations

- Resource-oriented paths and HTTP methods: collection `GET`/`POST`; item `GET`/`PUT`/`DELETE`.
- JSON request validation and consistent JSON error responses.
- Mutex-protected in-memory repository to keep this starter dependency-free.
- Graceful shutdown on SIGINT/SIGTERM.
- JSON request logs, a request counter, and Kubernetes liveness/readiness probes.
- Non-root, read-only container and Kubernetes security context.
- The `/metrics` endpoint is a minimal Prometheus text exposition example; it is not a full production instrumentation setup.

## Suggested next milestones

1. Add PostgreSQL, migrations and integration tests.
2. Add API contract documentation with OpenAPI.
3. Add request IDs, tracing and latency/error metrics.
4. Add Helm chart and environment-specific configuration.
5. Add Terraform for a cloud environment and document deployment.
6. Add authentication, authorisation and secrets management.
7. Load-test and document scaling behaviour and trade-offs.

## Before publishing

Run the commands above, fix any issues, add screenshots or a short demo, and push to your own GitHub repository. Do not describe the service as deployed to Kubernetes or production unless you have actually deployed and verified it.
