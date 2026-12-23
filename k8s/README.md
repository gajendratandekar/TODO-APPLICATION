# Run the app in Kubernetes on your laptop

Words used here:

- **Container:** a program packed with everything it needs.
- **Kubernetes:** a manager that keeps containers running.
- **Cluster:** one running Kubernetes.
- **k3d:** runs a small cluster inside Docker.
- **kubectl:** the command that talks to Kubernetes.
- **Pod:** one running copy of a program.
- **Namespace:** a named area inside the cluster that keeps this app's parts together.
- **Secret:** where Kubernetes keeps private values, such as the login key.

You need Docker Desktop running, `k3d`, `kubectl`, and the `.env` file from the main `README.md`.
Stop any copy of the app that is already running on ports 8081 or 8082.
The `JWT_SECRET` line in `.env` must have no quotes and no spaces.

## First time

Run these in PowerShell, from the project root.

```powershell
k3d cluster create todo --no-lb --k3s-arg "--disable=traefik@server:0" --api-port 127.0.0.1:6550 -p "127.0.0.1:8081:30081@server:0:direct" -p "127.0.0.1:8082:30082@server:0:direct"
```

```powershell
docker build -t fde-auth:local services/auth
docker build -t fde-todo:local services/todo
docker save --platform linux/amd64 -o app.tar fde-auth:local fde-todo:local
docker cp app.tar k3d-todo-server-0:/tmp/app.tar
docker exec k3d-todo-server-0 ctr -n k8s.io images import /tmp/app.tar
Remove-Item app.tar
```

```powershell
kubectl --context k3d-todo create namespace todo
kubectl --context k3d-todo -n todo create secret generic jwt --from-env-file=.env
kubectl --context k3d-todo apply -f k8s/app.yaml
kubectl --context k3d-todo -n todo wait --for=condition=available deployment --all --timeout=180s
```

A warning about a missing `last-applied-configuration` annotation is harmless.

(`k3d image import` is not used: on the computer this was built on, it skipped the images without an error. Kubernetes downloads Valkey by itself.)

Then open http://localhost:8081/docs and http://localhost:8082/docs.

## Look around

```powershell
kubectl --context k3d-todo -n todo get pods
kubectl --context k3d-todo -n todo logs deployment/todo
```

Try this: delete the pods and watch Kubernetes start new ones. Your data stays.

```powershell
kubectl --context k3d-todo -n todo delete pod -l app=todo
kubectl --context k3d-todo -n todo get pods
```

## After you change the code

```powershell
docker build -t fde-todo:local services/todo
docker save --platform linux/amd64 -o app.tar fde-todo:local
docker cp app.tar k3d-todo-server-0:/tmp/app.tar
docker exec k3d-todo-server-0 ctr -n k8s.io images import /tmp/app.tar
Remove-Item app.tar
kubectl --context k3d-todo -n todo rollout restart deployment/todo
```

For the other service, change only three things: `fde-todo:local` to `fde-auth:local`, `services/todo` to `services/auth`, and `deployment/todo` to `deployment/auth`. Keep every other `todo`: it is also the name of the cluster.

## Monitoring

- **Prometheus** collects numbers from both services (their `/metrics` page).
- **Grafana** draws those numbers as charts.
- **Jaeger** shows the timing of single requests (called traces).

**If you made your cluster before monitoring was added,** first update the app: run the `docker build` ... `Remove-Item` block from "First time" again, then:

```powershell
kubectl --context k3d-todo apply -f k8s/app.yaml
kubectl --context k3d-todo -n todo rollout restart deployment/auth deployment/todo
```

Then start the three tools:

```powershell
kubectl --context k3d-todo apply -f k8s/monitoring.yaml
kubectl --context k3d-todo -n todo wait --for=condition=available deployment --all --timeout=300s
```

Until these are running, the service logs may show errors about sending traces. They are harmless.

A **port-forward** connects a port on your computer to a program inside the cluster. A **dashboard** is a page of charts. To open a tool, run its command in a new PowerShell window, leave that window open, and visit the address. `Ctrl+C` closes it.

```powershell
kubectl --context k3d-todo -n todo port-forward svc/grafana 3000:3000
```

Grafana: http://localhost:3000 shows the "FDE Todo App" charts. Use the app for a minute to see lines.

```powershell
kubectl --context k3d-todo -n todo port-forward svc/jaeger 16686:16686
```

Jaeger: http://localhost:16686, choose the service `todo` and the operation `GET /v1/todos` (after you have listed your tasks once), then press **Find Traces**. Without an operation you mostly see Kubernetes checking the service (`GET /openapi.yaml`), which also adds a little traffic to the charts.

```powershell
kubectl --context k3d-todo -n todo port-forward svc/prometheus 9090:9090
```

Prometheus: http://localhost:9090, type `http_requests_total` and press **Execute**.

The monitoring data is lost when these pods restart. Your users and tasks are not.

## Stop, start, remove

```powershell
k3d cluster stop todo
k3d cluster start todo
```

This removes the cluster **and the users and tasks saved in it**:

```powershell
k3d cluster delete todo
```
