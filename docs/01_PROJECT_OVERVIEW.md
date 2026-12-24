# 1. Project overview

## In one sentence

This is a **to-do list app** that works over the internet's language (HTTP): you make an account, log in, and keep your own list of tasks that nobody else can see.

## The most important thing to understand first

There are **two different "projects"** inside this repository (the folder that Git saves). Keep them apart in your head.

| | The app | The build team |
| :--- | :--- | :--- |
| What it is | Two Go programs | Claude: one supervisor and five worker agents |
| When it runs | When a user sends a request | Only while we were building |
| Contains AI? | **No** | Yes |
| Where it lives | `services/` | `CLAUDE.md` and `.claude/agents/` |

Think of a house and the builders. The builders (agents) made the house (app). When you turn on a tap in the house, no builder is involved.

So if someone asks "which agent handles my login request?", the honest answer is **none**. Ordinary Go code does.

## What problem does it solve?

- **For a user:** a private list of things to do.
- **For you, the owner:** a way to **learn**. Decision D1 in [decisions.md](decisions.md) says the main goal is learning: how a backend is structured, and how to work with several AI agents the way your mentor does.

## Who uses it?

A person (or another program) who can send HTTP requests. There is **no web page of our own** (decision D3). You use the app through **Swagger UI**, a ready-made page that lists every request and has a "Try it out" button.

## Main features

| Feature | In plain words |
| :--- | :--- |
| Register | Make an account with an email and password |
| Log in | Prove who you are and get a temporary pass, called a **token** |
| Tasks | Create, list, read, change and delete your own tasks |
| Privacy | You can never see another user's task |
| Request limit | At most 60 task requests per user in each one-minute window (see 19.6) |
| Health check | A page that says whether the app and its storage are working |
| API pages | `/docs` on each service |
| Monitoring | Charts and request timings |

Details of each are in [19_FEATURE_DOCUMENTATION.md](19_FEATURE_DOCUMENTATION.md).

## How does it work, very simply

There are two separate programs, like two counters in an office:

1. **The `auth` counter** (port 8081) checks who you are. You give your email and password. It gives you a **token**, like a visitor badge that expires after 1 hour.
2. **The `todo` counter** (port 8082) keeps your tasks. You show the badge with every request. It checks the badge is real, then does what you asked.

The clever part: the `todo` counter **never phones the `auth` counter**. Both know the same secret key, so `todo` can check by itself that `auth` really made the badge.

(A **port** is like a room number on your computer. It tells a message which program to go to.)

## Why these technologies? (short version)

| Technology | Why |
| :--- | :--- |
| Go | The chosen project language |
| go-kit | Splits each service into 4 clear layers |
| SQLite | A database in one file, nothing to install or run |
| Valkey | Very fast counting, for the request limit |
| Docker and k3d | Practise running an app the way real teams do |
| Prometheus, Grafana, Jaeger | See what the app is doing |

Full list: [03_TECHNOLOGY_STACK.md](03_TECHNOLOGY_STACK.md).

## How was it built?

As nine GitHub issues (small work items), all closed:

| Issue | What it added |
| :--- | :--- |
| #1 | User stories (what to build) |
| #2 | Database design and table creation |
| #3 | API descriptions and Swagger UI |
| #4 | The `auth` service |
| #5 | The `todo` service and request limit |
| #6 | End-to-end tests |
| #7 | Load tests |
| #8 | Containers and Kubernetes |
| #9 | Monitoring |

## What this app is not

- It is not on the internet. It runs on your laptop. In Kubernetes only your laptop can reach it; with `go run`, see the warning in 18.1.
- It is not ready to be put online as it is. See [16_SECURITY_AND_ERROR_HANDLING.md](16_SECURITY_AND_ERROR_HANDLING.md).
