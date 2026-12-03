# Publish the synthesized feedback to Notion, on each course page
Objective: besides dashboard.html, `npm run dashboard` can publish the synthesized insights to Notion, as a "Feedback" subpage inside the page of each course.
Branch: feat/notion-insights. Delivery: ask-on-risk. Runner: `go test -race ./...` from `server/`.

## Specs
- S1 "lo que quiero realmente con Notion es exportar ahi la informacion sintetizada digamos, que en vez de hacer el dashboard que guarde en notion la info de una manera x que querramos". The synthesis output goes to Notion as an alternative to the dashboard: a new output port, with the dashboard and Notion as two adapters of it.
- S2 "la idea que tengo de navegar por notion es ir a la pagina del curso y ahi tener la info del feedback a priori, por ahora". The feedback lives on the page of the course, in Notion.
- S3 "1, una base de datos de Cursos". Answer to: how do I find the course page? A Notion database of courses where each page has a text column with the course id (the id the widget sends, e.g. `agentes-java`).
- S4 (assumption) The feedback is a child page called "Feedback" of the course page, replaced on every run (always the latest, same address). Content: headline, what to improve, what works, topics, per-module table, usage funnel. A course with no page in the database is reported and skipped; no course page is ever created.
- S5 (assumption) Nothing changes by default: without `-to`, a terminal asks where to publish (dashboard.html or Notion) and a non-terminal writes dashboard.html as today. Synthesis still requires a real model.
- S6 Standard library only; the Notion token is never logged; the published content carries no learner id and no literal student text (it is the synthesis).
- S7 Docs, skill, `.env.example` and help updated in the same change. The adapter is checked against a fake of the Notion API only, and that is disclosed.

## Tasks
| ID  | Specs | Route  | Status  | Evidence |
| --- | ----- | ------ | ------- | -------- |
| T1  | S1    | inline | pending | insights.Publisher port, shared topic labels, dashboard adapter |
| T2  | S4 S6 | inline | pending | extract the Notion HTTP client shared by store and publisher |
| T3  | S2 S3 S4 S6 | inline | pending | Notion course feedback publisher |
| T4  | S3 S5 | inline | pending | config, composition |
| T5  | S5    | inline | pending | cmd/synthesize -to and questions |
| T6  | S7    | inline | pending | docs and skill |

## Log
- L1 (2026-12-03, user): "No a ver...lo que quiero realmente con Notion es exportar ahi la informacion sintetizada digamos, que en vez de hacer el dashboard que guarde en notion la info de una manera x que querramos"
- L2 (2026-12-03, user): "mmmm la idea que tengo de navegar por notion es ir a la pagina del curso y ahi tener la info del feedback a priori, por ahora"
- L3 (2026-12-03, user): "1, una base de datos de Cursos"
- L4 (2026-12-03) Open: the raw-reports Notion store of the previous change (REPORTS_STORE=notion) is probably not what the user wants; whether to remove it is a separate decision for the user.
