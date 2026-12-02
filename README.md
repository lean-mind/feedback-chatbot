# Sirvi feedback

Feedback chatbot for online courses, with the Sirviendo Código mascot. Any course site embeds
the `<sirvi-feedback>` web component; a small Go server keeps the OpenRouter API key, talks to
the model, stores the structured feedback and serves the widget bundle.

> This directory is self-contained so it can move to its own repository as is
> (`git subtree split --prefix=sirvi-feedback`). Nothing in it depends on the course app, and
> the course app (`../frontend`) only attaches it with a `<script>` tag, like any other site.

| Directory    | Contents                                                                                                                                           |
| ------------ | -------------------------------------------------------------------------------------------------------------------------------------------------- |
| `server/`    | Go module (standard library only): API, prompt, OpenRouter adapter, report store.                                                                  |
| `widget/`    | Vue custom element built into one `sirvi-feedback.js`, plus a demo page.                                                                           |
| `docs/`      | Landing page with diagrams (`docs/index.html`), model connection guide and migration plan to its own repository (`docs/MIGRACION.md`), in Spanish. |
| `Dockerfile` | One image with the server and the widget, ready for Coolify.                                                                                       |

```
course page ──<script>──▶ /widget/sirvi-feedback.js
     │
     └─ <sirvi-feedback> ──POST──▶ /api/feedback/chat ──▶ OpenRouter ──▶ DeepSeek
                                        │
                                        └─▶ /data/reports.jsonl ◀── GET /api/feedback/reports (admin)
```

## Embed the widget in any course

```html
<script src="https://feedback.example.com/widget/sirvi-feedback.js" defer></script>
<sirvi-feedback
  endpoint="https://feedback.example.com/api/feedback/chat"
  course-id="agentes-java"
  course-name="Desarrollo de agentes en Java"
></sirvi-feedback>
```

| Attribute     | Required | Description                                                                          |
| ------------- | -------- | ------------------------------------------------------------------------------------ |
| `course-id`   | yes      | Stable id: lowercase letters, digits and dashes (max 64). Reports are grouped by it. |
| `course-name` | no       | Name Sirvi uses in the conversation.                                                 |
| `endpoint`    | no       | Chat endpoint. Defaults to `/api/feedback/chat` on the same origin.                  |
| `theme`       | no       | `light` switches to the light palette. Dark by default.                              |

The page origin must be listed in `ALLOWED_ORIGINS`.

Sirvi invites the student at the start of the course automatically. Tell it when a module is
finished, or open it from your own link:

```js
window.SirviFeedback.moduleCompleted({ id: 'modelos', name: 'Modelos' })
window.SirviFeedback.open()
```

Each invitation appears once per course and browser (`localStorage`).

Restyle it from the host page by overriding its tokens (see
`widget/src/tokens.css` for the full list):

```css
sirvi-feedback {
  --sirvi-accent: #3ab2c1;
  --sirvi-z-index: 1000;
}
```

## API

| Method | Path                              | Description                                                                                                                       |
| ------ | --------------------------------- | --------------------------------------------------------------------------------------------------------------------------------- |
| `POST` | `/api/feedback/chat`              | `{ context, messages }` → `{ reply, feedback, conversationComplete }`. CORS restricted to `ALLOWED_ORIGINS`, rate limited per IP. |
| `GET`  | `/api/feedback/reports?courseId=` | Stored reports. Requires `Authorization: Bearer $ADMIN_TOKEN`; disabled when `ADMIN_TOKEN` is empty.                              |
| `GET`  | `/healthz`                        | Liveness: `{"status":"ok"}`.                                                                                                      |
| `GET`  | `/widget/sirvi-feedback.js`       | Widget bundle.                                                                                                                    |

Chat errors: `400 invalid-request`, `403 origin-not-allowed`, `413 request-too-large`,
`429 rate-limited`, `502 upstream` (key, credits or model id), `502 invalid-model-output`
(the model did not answer with the expected JSON).

```bash
curl -H "Authorization: Bearer $ADMIN_TOKEN" \
  "https://feedback.example.com/api/feedback/reports?courseId=agentes-java"
```

## Configuration

| Variable                | Default                        | Description                                                                                                     |
| ----------------------- | ------------------------------ | --------------------------------------------------------------------------------------------------------------- |
| `OPENROUTER_API_KEY`    | — (required)                   | OpenRouter key. Runtime only: never expose it at build time.                                                    |
| `ALLOWED_ORIGINS`       | — (required)                   | Comma-separated course origins, e.g. `https://curso.leanmind.es,https://labs.leanmind.es`. `*` allows any site. |
| `OPENROUTER_MODEL`      | `deepseek/deepseek-chat`       | Any OpenRouter model id that accepts `response_format`.                                                         |
| `ADMIN_TOKEN`           | empty                          | Enables the reports endpoint. Use a long random value (`openssl rand -hex 32`).                                 |
| `RATE_LIMIT_PER_MINUTE` | `20`                           | Chat requests per client IP and minute. `0` disables it.                                                        |
| `TRUST_PROXY`           | `false` (`true` in the image)  | Read the client IP from the right-most `X-Forwarded-For` entry. Only behind a reverse proxy.                    |
| `DATA_DIR`              | `/data`                        | Where `reports.jsonl` is written. Mount a persistent volume here.                                               |
| `WIDGET_DIR`            | empty (`/widget` in the image) | Serves the widget bundle under `/widget/`.                                                                      |
| `PORT`                  | `8080`                         | Listening port.                                                                                                 |

## Deploy on Coolify (DigitalOcean)

1. **New resource › Application** from this Git repository. For a private repository use a
   deploy key or Coolify's GitHub App.
2. **Build pack / Build strategy:** `Dockerfile`.
   - **Base Directory:** `/sirvi-feedback` while it lives in the course repository; `/` once
     it has its own repository.
   - **Dockerfile Location:** `/Dockerfile`.
   - **Ports Exposes:** `8080`.
3. **Domains:** e.g. `https://feedback.example.com`. Point its DNS `A` record to the droplet.
4. **Environment variables:** `OPENROUTER_API_KEY`, `ALLOWED_ORIGINS`, `ADMIN_TOKEN` and,
   optionally, `OPENROUTER_MODEL` and `RATE_LIMIT_PER_MINUTE`. Set `OPENROUTER_API_KEY` and
   `ADMIN_TOKEN` to **Build time: Not available during build**: the image does not need them.
5. **Configuration › Persistent Storage › Add › Volume Mount**, **Destination Path** `/data`.
   Without it, reports are lost on every redeploy.
6. **Healthcheck:** the runtime image has no `curl`, so do not use the HTTP type. Either leave
   the dashboard health check disabled (Coolify then uses the Dockerfile `HEALTHCHECK`), or
   choose type **CMD** with command `/sirvi-feedback healthcheck`.
7. **Deploy**, then check `https://feedback.example.com/healthz` and embed the widget.

Notes:

- `reports.jsonl` suits one instance. Before running several replicas, move storage to a
  database (implement `feedback.ReportStore`).
- If Cloudflare or another proxy sits in front of Coolify, the right-most `X-Forwarded-For`
  entry is that proxy, not the student: rate limiting would then be shared. Adjust `clientIP`
  in `internal/httpapi/handler.go` before enabling it.

## Local development

```bash
# Terminal 1: server, serving the widget built in widget/dist
cd widget && npm install && npm run build -- --watch   # rebuilds on change
cd server
OPENROUTER_API_KEY=sk-or-v1-... \
ALLOWED_ORIGINS=http://127.0.0.1:5180,http://127.0.0.1:5173 \
DATA_DIR=./.data \
WIDGET_DIR=../widget/dist \
go run ./cmd/sirvi-feedback

# Terminal 2: widget demo page (proxies /api/feedback to :8080)
cd widget && npm run dev    # http://127.0.0.1:5180
```

The course app in `../frontend` loads `/widget/sirvi-feedback.js` and calls
`/api/feedback/chat` through its Vite proxy, so with the server running `npm run dev` there
shows Sirvi as well.

Build the image as Coolify does:

```bash
docker build -t sirvi-feedback .
docker run --rm -p 8080:8080 -e OPENROUTER_API_KEY=... -e ALLOWED_ORIGINS='*' sirvi-feedback
```

Checks:

```bash
cd server && go vet ./... && go test -race ./...
cd widget && npm run typecheck && npm run format:check && npm test
```

## Server layout

```
cmd/sirvi-feedback/   entry point, wiring and graceful shutdown
internal/feedback/    domain: conversation rules, prompt, model output parsing, service and ports
internal/openrouter/  LanguageModel adapter (OpenRouter chat completions)
internal/reports/     ReportStore adapter (JSON Lines file)
internal/httpapi/     HTTP adapter: routes, CORS, rate limit, admin auth, widget assets
internal/config/      environment variables
```
