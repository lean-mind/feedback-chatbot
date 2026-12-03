# Sirvi feedback: data phase 1 (analysable reports + usage funnel)

> **Nota (traspaso al repositorio propio):** este documento nació en el repositorio del curso.
> Las rutas con prefijo `sirvi-feedback/` son ahora la raíz de este repositorio (por ejemplo,
> `sirvi-feedback/server/...` es `server/...`) y los hashes de commit son de ese repositorio,
> anteriores al `git subtree split`: no existirán aquí. El resto sigue vigente.

Objective: make the data collected in the first trials analysable and ready to load into Postgres later: one report per conversation, anonymous learner, fixed topics, usage events and CSV export.
Branch: `PoC-chatbot-de-feedback` · Delivery: ask-on-risk (forecast > 400 lines) · Runners: `go test -race ./...` (server/), `npm test` (widget/).

## Specs

- S1 Acceptance means both: "Me refiero a las dos cosas en aceptacion para ver donde mejorar tanto en la satisfaccion del curso, como que usen sirvi." Satisfaction (rating, sentiment, topics) and Sirvi usage (funnel) must both be measurable.
- S2 One report per conversation: the widget sends a `conversationId`; the store keeps the latest report of each conversation (append-only JSONL, latest wins on read; Postgres upsert later).
- S3 Anonymous learner: the widget sends a random `learnerId` kept in `localStorage`, with no personal data, so expectations at course start can be compared with what the same learner says after modules.
- S4 Fixed topic taxonomy: every expectation, concern, highlight, pain point and suggestion carries one topic from a fixed list, assigned by the model in the same call.
- S5 Usage funnel events: invitation shown, invitation dismissed, chat opened (from invitation or not), conversation started (first student message), conversation completed. Client events go to `POST /api/feedback/events`; started/completed are recorded by the server.
- S6 CSV export (admin token): `GET /api/feedback/reports.csv` (one row per item, long format) and `GET /api/feedback/events.csv`, filterable by `courseId`, protected against spreadsheet formula injection.
- S7 Docs: README and landing describe the data model, topics, events and exports; the Postgres/dashboard phases are noted as next steps.
- Context (user, verbatim): "la idea del JSOn era para terminar teniendo una especie de .csv si quieres llamarlo de alguna manera con los topics y tal de feedback para mejorar el curso. No se si considerar que se plasme la cosa en un .json de feedback en el repositorio que se va rellenando para las priemras pruebas, pero luego vamos a terminar iterandolo en un postgress y que tengamos un dashboard con graficas en la que se muestre la aceptacion de los cursos y los topic de feedback, de manera sintetizada lo que esperaba la gente y lo qeu acabaron encontrando"
- Assumption: feedback stays on the server volume, not in the git repository (student opinions are personal data; agreed in the previous answer, not contradicted).

## Tasks

| ID  | Specs                    | Route  | Status | Evidence                                                                                                                                                                   |
| --- | ------------------------ | ------ | ------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| T1  | S2, S3, S4, S6 (reports) | inline | done   | RED observed (domain, store, export, endpoint, widget ids) · `go test -race ./...` ok · widget 12 tests ok · widget ids moved into T1 so the commit does not break the PoC |
| T2  | S1, S5, S6 (events)      | inline | done   | RED observed (domain events, event log, events CSV, endpoints, config) · `go test -race ./...` ok                                                                          |
| T3  | S2, S3, S5 (widget)      | inline | done   | ids shipped in T1; funnel test RED observed · widget 14 tests ok · docker smoke: event 204, server-only type 400, chat without ids 400, events.csv/reports.csv headers OK  |
| T4  | S7                       | inline | done   | README + landing updated · prettier ok · HTML parses                                                                                                                       |

Route evidence: units share the report/event contract and run in sequence; no writer trigger.

## Log

- L1 (2026-12-02, user, verbatim): "Me refiero a las dos cosas en aceptacion para ver donde mejorar tanto en la satisfaccion del curso, como que usen sirvi. Y sí haz la fase 1"
- L0 (proposal accepted): phase 1 = conversationId, learnerId, topic list, CSV export; plus usage events because acceptance includes Sirvi usage.
- L2 T1 committed. Widget ids (S2, S3) shipped with T1: the server now rejects conversations without them.
- L3 Known limit: conversation-started is recorded only after a successful model turn, so turns lost to provider errors do not appear in the funnel.
- L4 Feature closed: T1 b5f175c, T2 0f3007a, T3 0e0543d, T4 docs commit. Pending for the user: real DeepSeek run to see topics assigned; push/PR decision.
- L5 Fix: reports saved before topics (plain string lists, already in the user's server/.data) made List fail; Item.UnmarshalJSON reads strings as topic "other". Covered by a test mirroring the real file structure; Docker check with the real file denied.
- L6 (2026-12-02, user): failed again on 3rd turn, log "finish_reason=stop completion_tokens=32 reasoning_tokens=0". Thinking off confirmed; model answered in prose, copying past assistant turns sent as plain text. Fix: past replies sent as JSON + closing system reminder.
