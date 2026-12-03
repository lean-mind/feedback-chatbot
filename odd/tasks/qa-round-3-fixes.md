# QA round 3 fixes: report quality, rating question and startup

Objective: fix the medium findings of the second QA that can give false or lost data. Branch: `fix/report-quality-and-startup` · Delivery: ask-on-risk · Runners: `go test -race ./...` (server/), `npm test` (widget/).

## Specs

- S1 Reports must not mix or invent data: only feedback about the module being rated goes into a module report; `experienceLevel` is `unknown` unless the student said it; contradictory opinions keep both sides; nothing is added that the student did not say.
- S2 A conversation with nothing about the course (emojis, punctuation, greetings) produces no report: the prompt asks for `feedback: null` and the server drops a report with no ideas and no rating, so the student is not told "Feedback registrado" for it.
- S3 Sirvi asks for the module rating at most once; if it is ignored or refused, it does not ask again. A rating given in words ("notable") is turned into a number.
- S4 The server checks at startup that the data folder is writable and exits with a clear message, instead of answering 500 to every student.
- S5 The dashboard ids of courses cannot collide with the page's own ids (`ranking`, `ranking-title`…).
- S6 (assumption) The 40-courses navigation (index, back-to-ranking, collapsing) and the long-name column squeeze are left for when there are many courses; low and info findings stay open.

## Tasks

| ID  | Specs      | Route  | Status | Evidence                                                                                                                                                                                                       |
| --- | ---------- | ------ | ------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| T1  | S4         | inline | done   | feat(server): refuse to start… · RED→GREEN; real read-only folder: server exits 1 with a clear message                                                                                                         |
| T2  | S2         | inline | done   | fix(server): do not store or announce a report with no ideas and no rating · RED→GREEN                                                                                                                         |
| T3  | S1, S2, S3 | inline | done   | 117abaa · prompt rules + ratingAlreadyAsked reminder; real DeepSeek: rating asked once (aspect_only 3→1), 'un notable' → 4, other-module leak 3→1 items, emoji chat → no report, invented 'beginner' → unknown |
| T4  | S5         | inline | done   | 117abaa · ids prefixed curso- and titles end in _titulo (ids cannot contain _), RED→GREEN                                                                                                                      |
| T5  | S1–S5      | inline | done   | 117abaa · all checks pass; personas compared old vs new                                                                                                                                                        |

## Log

- L1 (2026-12-03, user): "Sí, empieza por ahí" (after my recommendation to fix the invented/mixed report data, the repeated rating question and the read-only data folder first).
- L2 (2026-12-03) Findings come from the second five-agent QA: conversation (rating repeated up to 3 times, "un notable" not mapped, other modules leak, invented experienceLevel and suggestion, emoji-only chat stores a positive report), data (read-only data dir starts but every chat is 500), dashboard (course id `ranking` collides with page ids).
- L3 (2026-12-03) First prompt-only attempt did not stop the repeated rating question (aspect_only still asked twice, 'un notable' ignored): added a deterministic reminder built from the history (ratingAlreadyAsked) and a word-rating rule; re-measured.
