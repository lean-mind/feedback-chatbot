# Sirvi feedback: embeddable widget + standalone server

> **Nota (traspaso al repositorio propio):** este documento nació en el repositorio del curso.
> Las rutas con prefijo `sirvi-feedback/` son ahora la raíz de este repositorio (por ejemplo,
> `sirvi-feedback/server/...` es `server/...`) y los hashes de commit son de ese repositorio,
> anteriores al `git subtree split`: no existirán aquí. El resto sigue vigente.

Objective: turn the Sirvi feedback chatbot PoC into an embeddable Web Component plus a standalone Go server deployable on Coolify (DigitalOcean).
Branch: `PoC-chatbot-de-feedback` · Delivery: ask-on-risk (forecast > 400 lines; chain strategy asked at close) · Runners: `go test ./...` (feedback-server), `npm test` (frontend).

## Specs

- S1 Embeddable: "deberia poder ser un incrustable de .html o tal", "fácil de exportar e importar/instalar en un nuevo curso u otra pagina web". Install with one `<script>` plus one `<sirvi-feedback>` tag; works on pages without Vue and without the app's CSS.
- S2 "hazlo como Web Component". Shadow DOM, own default tokens, overridable from the host page.
- S3 Course hooks: the host page signals course start (automatic) and module completion through a public API, without depending on the app router.
- S4 Server: "el servidor lo que consideres que sea optimo, como si usamos Go, Java, .NET o tal". Chosen: Go (stdlib only). Keeps the OpenRouter key server-side, adds courseId to prompt and reports, CORS allowlist, per-IP rate limit, request validation, persistent reports and an admin read endpoint.
- S5 Deploy: "Coolify + digital ocean". Dockerfile that builds widget + server into one image, health check, persistent volume, documented env vars.
- S7 Separate repository: "La idea de este codigo es acabar llevandolo a un repositorio, lo comento por si lo quieres poner en un modulo separado simulando que esta en otro repo y que lo adjuntas a la web". `sirvi-feedback/` is self-contained (server, widget with its own package.json, Dockerfile, docs); the course app imports none of its code and attaches it with a `<script>` tag plus the public `window.SirviFeedback` API.
- S8 Provider: "al final no voy a usar OpenRouter, he sacado directamente una APIKEY de DeepSeek". Server talks to DeepSeek directly by default (OpenAI-compatible API, `deepseek-flash`, thinking disabled, one retry on blank JSON output); OpenRouter stays as an optional preset. Env vars become `LLM_PROVIDER`, `LLM_API_KEY`, `LLM_MODEL`, `LLM_BASE_URL`. Docs updated.
- S6 The course app keeps working with the same widget (dogfooding) and the previous behavior: invitation at course start and after changing module group.

## Tasks

| ID  | Specs          | Route  | Status | Evidence                                                                                                                                                                                                                                                        |
| --- | -------------- | ------ | ------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| T1  | S4             | inline | done   | cc318ab, e465380 · domain/adapter RED observed, httpapi tests written with code · `go test -race ./...` 56 passed                                                                                                                                               |
| T2  | S1, S2, S3, S6 | inline | done   | c6a76fc · `npx vitest run src/sirvi-feedback` 10 passed · standalone bundle smoke test in jsdom OK (32.5 kB gzip)                                                                                                                                               |
| T4  | S7, S5, S6     | inline | done   | 5746545 · server `go test -race` ok · widget typecheck/format/10 tests/build ok · `docker build` from sirvi-feedback/ + smoke (healthz 200, widget 200) · App contract test (mutation-checked) · index.html env substitution checked for empty and absolute URL |
| T5  | S8             | inline | done   | 1f528ae (code) + docs commit · RED observed for llm, retry and config tests · `go test -race ./...` ok · docker smoke reaches api.deepseek.com (401 with fake key, log provider=deepseek model=deepseek-flash) · diagrams re-rendered                           |
| T3  | S5             | inline | done   | 67a909a · `docker build` OK (9.34 MB) · container smoke: healthz 200, widget 200, preflight 204, foreign origin 403, OpenRouter reached (401 with fake key), /data writable by uid 65532                                                                        |

Route evidence: no writer trigger (units are sequential: T2 depends on T1's API contract); parent works inline.

## Log

- L1 (2026-12-02, user, verbatim): "Coolify + digital ocean, hazlo como Web Component, el servidor lo que consideres que sea optimo, como si usamos Go, Java, .NET o tal"
- L0 context (2026-12-02, user, verbatim): "esto del chatbot gustó mucho, pero vamos a tener que hacerlo facil de exportar e importar/instalar en un nuevo curso u otra pagina web, entonces deberia poder ser un incrustable de .html o tal"
- L2 Baseline PoC committed as 4ae77a6. Decision: Go server (small static binary, low RAM on a droplet, no deps). Widget served by the same server at `/widget/sirvi-feedback.js`.
- L3 (2026-12-02) Independent verifier (items 2 security, 5 delivery): S1-S6 pass, no blockers. Fixed note: body cap 64 KiB < largest valid conversation, raised to 256 KiB (e465380). Kept TRUST_PROXY=true in image (Coolify always fronts with Traefik; README warns).
- L4 Pre-existing failures on base (unchanged): vite/source-publication.test.ts "builds a real synthetic entry…", 3 eslint ban-ts-comment in untouched tests.
- L5 Next: user decides push/PR and chain strategy (~2,500 authored lines across 4 commits); real OpenRouter + Coolify deploy not exercised.
- L6 (2026-12-02, user, verbatim): "La idea de este codigo es acabar llevandolo a un repositorio, lo comento por si lo quieres poner en un modulo separado simulando que esta en otro repo y que lo adjuntas a la web". Chain-strategy question left unanswered; superseded until T4 lands.
- L7 (2026-12-02) T4 done in 5746545: sirvi-feedback/{server,widget,docs,Dockerfile}; course app attaches widget via index.html <script> + <sirvi-feedback>, calls window.SirviFeedback only. Leftovers I could not delete (permission denied): frontend/dist-widget/ (stale build, untracked), duplicate sirvi-feedback/widget/.prettierrc.json. No new independent verifier: change is a move plus wiring, previous verifier covered content; Docker path re-verified by build + smoke.
- L8 (2026-12-02, user, verbatim): "mejor cambiar esto VITE_SIRVI_FEEDBACK_URL a algo mas generico que no este anclado a VITE, no? rollo CHATBOT_FEEDBACK_URL". Done with a transformIndexHtml plugin exposing only CHATBOT_FEEDBACK_URL (envPrefix would expose every CHATBOT_* var); .env.development/.env.production removed (default empty).
- L9 (2026-12-02, user, verbatim): "Ahora necesito que me hagas 2 documentos, uno en .html con diagramas y flujos de como funciona la aplicacion, la arquitectura y explicacion e idea de qu'e problema pretende resolver y cómo integrarlo a otras webs donde se necesite, que esto sera el tipico README de landing al repositorio. Y otro documento de migración a un repositorio unico de qué se tiene que hacer y cosas a tener en cuenta y tal, eso puede estar en un markdown". Done: sirvi-feedback/docs/index.html (4 inline SVG diagrams, rendered and checked), sirvi-feedback/docs/MIGRACION.md.
- L10 (2026-12-02, user, verbatim): "a y el .../sirvi-feedback/README.md mejor en español ya que aqui usamos el español". Translated; fixed local-dev block (watch build blocked the terminal before go run).
- L11 (2026-12-02, user, verbatim): "Por cierto, al final no voy a usar OpenRouter, he sacado directamente una APIKEY de DeepSeek". Verified docs: base https://api.deepseek.com, POST /chat/completions, models deepseek-flash / deepseek-v4-pro, thinking on by default (disable with thinking:{type:disabled}), JSON mode may return blank content -> retry, 401 bad key, 402 no balance.
- L12 T5 done. Note: DeepSeek 401 error body echoes the last 4 key chars (masked) into server logs only. Real DeepSeek key not exercised.
- L13 (2026-12-02, user): real DeepSeek key -> widget showed duplicated user message after a failed send, and log "invalid model output: unexpected end of JSON input" twice. Cause (most likely, not reproduced without key): prompt pseudo-schema is not valid JSON; DeepSeek JSON mode blanks invalid output. Fixed with a valid JSON example, adapter diagnostics (finish_reason, tokens), max_tokens 2048, widget restores failed message to the input.
