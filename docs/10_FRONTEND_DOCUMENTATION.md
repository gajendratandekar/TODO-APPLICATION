# 10. Frontend

## There is no frontend of our own

A **frontend** is the screen a user sees. This project has **no HTML, CSS or screen code** written by us. Decision D3: "No web page. The app is used through Swagger UI."

## What you use instead: Swagger UI

| Question | Answer |
| :--- | :--- |
| What is it? | A ready-made page that lists API requests with "Try it out" buttons |
| Where? | http://localhost:8081/docs and http://localhost:8082/docs |
| Where does the code come from? | The library `github.com/swaggest/swgui` (package `v5emb`), packed inside each service |
| How is it connected? | `mux.Handle("/docs/", v5emb.New(<title>, "/openapi.yaml", "/docs/"))` |
| What does it read? | `/openapi.yaml`, which the service serves from memory |

`/docs` (without the last slash) redirects to `/docs/`.

## How the page talks to the backend

```mermaid
sequenceDiagram
    participant B as Your browser
    participant S as Service
    B->>S: GET /docs/
    S-->>B: the Swagger UI page
    B->>S: GET /openapi.yaml
    S-->>B: list of requests
    B->>S: your request, sent by the page
    S-->>B: JSON answer, shown on the page
```

**What it means:** the page is downloaded once, learns what the API offers, and then sends ordinary requests.

## Using the token

1. On the `auth` page, log in and copy `access_token`.
2. On the `todo` page, press **Authorize** and paste it (the page adds the word `Bearer`).

The two pages are on different ports and do not share the token.

## The other "screens"

Grafana and Jaeger have their own web pages. We did not write them; we only configured Grafana's one dashboard in `k8s/monitoring.yaml`.

## If you want a real frontend later (not implemented)

It would need: pages for login and tasks, a safe place to keep the token, and either being served from the same address as the APIs or **CORS** settings (browser permission for one address to call another). No CORS settings exist today.
