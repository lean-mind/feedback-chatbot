# Synthesis dashboard (MVP)

Objective: a command that synthesises every course's feedback with the LLM into a JSON file and a self-contained, elegant HTML dashboard. Branch: `feat/synthesis-dashboard` · Delivery: ask-on-risk · Runners: `go test -race ./...` (server/), `npm test` (widget/).

## Specs

- S1 Report quality (prompt): one idea per list item and never the same idea in two lists; clear meaning for each list. Assumption: "concerns" = worries about what is coming, "painPoints" = problems already lived.
- S2 Rating: in `module-completed` conversations Sirvi asks for a 1–5 rating before saying goodbye (only if the student has not given it), and `satisfaction` stores only a rating of the module/course, not of one aspect.
- S3 Topic `media` (audio, video, slides, materials) is added to the closed taxonomy, README and docs.
- S4 User (verbatim, L1): "el proceso que procesa todas las reviews de los cursos guarda la info en un .json luego un .html puede verse como el dashboard de manera elegante pintando la opiniones sintetizadas de los cursos".
- S5 Numbers (report count, average satisfaction, topic counts, usage funnel) are computed by code; the LLM only writes the synthesis (what to improve, what works) per course. Input to the LLM has no learnerId.
- S6 Outputs `insights.json` and a single self-contained `dashboard.html` (data embedded, opens with double click) in `.data/exports/` (git-ignored). Dashboard follows `brand-ui-system`, is accessible, light/dark, and ranks courses by satisfaction showing the number of ratings.
- S7 Goal (verbatim, L3): "Para poder un humano de manera sencilla saber lo que tiene que mejorar en cada curso y que cursos esta mejor valorados".

## Tasks

| ID  | Specs      | Route  | Status | Evidence                                                                                                                                                                         |
| --- | ---------- | ------ | ------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| T1  | S1, S2, S3 | inline | done   | 9df9f45 · RED→GREEN prompt/topic tests · real DeepSeek: frustrated learner 10→5 items, audio→media, injection no longer sets satisfaction, rating asked when missing             |
| T2  | S4, S5     | inline | done   | 72b01c7 · internal/insights: Compute (numbers, distinct conversations in funnel), Synthesizer via LanguageModel port, no learnerId to model, retry once; RED→GREEN               |
| T3  | S4, S6, S7 | inline | done   | dda1b64 · cmd/synthesize, internal/dashboard (html/template, embedded, no JS), config.LoadModel; tests: escaping, self-contained, token block equals docs/index.html, files 0640 |
| T4  | S1–S7      | inline | done   | dda1b64 · real DeepSeek: 14 reports/3 courses, synthesis 7 s; axe-core 0 violations dark/light/mobile; no learnerId/key in outputs                                               |

## Log

- L1 (2026-12-02, user): "Vale, se me ocurre que como mvp podemos hacer una cosa, que el proceso que procesa todas las reviews de los cursos guarda la info en un .json luego un .html puede verse como el dashboard de manera elegante pintando la opiniones sintetizadas de los cursos"
- L2 (2026-12-02) Agreed design: `go run ./cmd/synthesize`; code computes metrics, LLM synthesises per course; HTML embeds the data because browsers block fetching a local .json from file://; prompt fixes first (duplicated ideas inflated topic counts, only 3/6 real reports had satisfaction, no topic for audio/video).
- L3 (2026-12-02, user, earlier goal): "el siguiente paso sera hacer un dashboard que pinte lo que un procesador que pasara por un LLM para sintetizar todos los comentarios y categorizarlos. Para poder un humano de manera sencilla saber lo que tiene que mejorar en cada curso y que cursos esta mejor valorados"
- L4 (2026-12-02, user): "Si" (approves the design, starting with the prompt changes).
- L5 (2026-12-02) T1 done. Known limit: a bare "Un 4" given to a pacing question can still be stored as the module rating (model judgement).
- L6 (2026-12-02) T4 UX fixes from browser review: reliable averages rank before few-rating ones (MinRatings=3), 'Lo más urgente' column, decimal comma, focusable labelled scroll regions, stacked ranking rows on phones.
