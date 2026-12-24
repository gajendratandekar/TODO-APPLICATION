# 21. Troubleshooting

| What you see | Likely reason | What to do |
| :--- | :--- | :--- |
| `JWT_SECRET must be set to at least 32 characters...` | No `.env`, or a short value, space or `#` | Fix `.env`; start again |
| `listen tcp :8081: bind: ...` | Something already uses the port | Stop the other copy, or stop the cluster: `k3d cluster stop todo` |
| `401 unauthorized` | No token, expired (1 hour), or services use different secrets | Log in again; paste into **Authorize** |
| `401 invalid_credentials` | Wrong email or password | Check them |
| `404` for your task | Wrong id, deleted, or another user's | List your tasks |
| `429 rate_limited` | More than 60 in a minute | Wait the `Retry-After` seconds |
| `todo` `/health` shows `valkey: unavailable` | Valkey is not running | `docker start fde-valkey`. Tasks still work |
| No 429 ever | Valkey is off | Same |
| `go` or `k6` not recognised | Window opened before installing | Open a new PowerShell |
| Docker: cannot connect | Docker Desktop not running | Start it |
| Docker: port 6379 in use | Another Valkey runs | `docker ps` |
| Pod shows `ImagePullBackOff` | The image was not imported into the cluster | Repeat the import commands in `k8s/README.md` |
| Pod shows `CreateContainerConfigError` | The Secret `jwt` is probably missing | Create it from `.env`; check `kubectl ... describe pod` |
| Logs show trace sending errors | Jaeger not started | Apply `monitoring.yaml`, or ignore |
| Grafana chart empty | No requests yet, or old images without metrics | Use the app; see "Monitoring" in `k8s/README.md` |
| The 429 line stays flat after the first burst | Prometheus cannot measure a counter's very first value | Run the burst again |
| Jaeger shows only `/openapi.yaml` | Kubernetes health checks | Choose an operation such as `GET /v1/todos` |
| Port-forward stops | The window was closed or the pod restarted | Run it again |
| `e2e-auth.exe` keeps running | A test run was killed | End that process |
| An agent cannot load a skill | Plugin not installed | `/plugin` |

## Where to look

```powershell
kubectl --context k3d-todo -n todo get pods
kubectl --context k3d-todo -n todo logs deployment/todo
kubectl --context k3d-todo -n todo logs deployment/auth
```

When running with `go run`, read the service's own window.
