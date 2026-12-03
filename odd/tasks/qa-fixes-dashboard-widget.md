# QA fixes: dashboard and widget

Objective: fix the high and medium defects the five-agent QA found in the synthesis dashboard and the widget. Branch: `fix/qa-dashboard-widget` · Delivery: ask-on-risk · Runners: `go test -race ./...` (server/), `npm test` (widget/).

## Specs

- S1 A synthesis run that fails must never destroy a good dashboard: if every course that has comments fails, `cmd/synthesize` writes nothing and exits 1; if only some fail, it writes the files and exits 2; the page shows a banner. insights.json and the HTML never contain the raw provider error (only a short Spanish cause); the detail goes to stderr.
- S2 A course whose comments are all positive is valid: `improve` may be empty and the page says nothing urgent was reported.
- S3 `cmd/synthesize` fails with a clear message when `-data` does not exist or holds no feedback, and never creates the folder; the page handles zero courses.
- S4 "Lo más urgente" tells apart: no comments, synthesis failed, nothing urgent.
- S5 Long unbroken names do not overflow the page; the dashboard prints legibly (light colours) and the ranking is not clipped.
- S6 Widget at 320x256 (400% zoom): the text box and Send stay reachable.
- S7 Widget keyboard: focus moves into the panel on open and back to the launcher on close; Escape closes; focus stays in the text box after sending.
- S8 Widget request has a client timeout, so Send is enabled again and the student sees a clear message; the message list has an accessible name and focus, and says who wrote each message.
- S9 (assumption) The host `html{font-size}` rem issue and the JSONL corruption issue are out of scope for this change.

## Tasks

| ID  | Specs          | Route  | Status | Evidence                                                                                                                                                                                                                               |
| --- | -------------- | ------ | ------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| T1  | S1             | inline | done   | ef6be5e · RED→GREEN; real run: bad key exit 1, dashboard sha unchanged, no request_id in insights.json; typo/empty folder exit 1 and nothing created                                                                                   |
| T2  | S2, S3, S4, S5 | inline | done   | c1a08d5 · RED→GREEN; real DeepSeek: positive-only course synthesised with empty improve ('Nada urgente'); 300-char names wrap (no overflow at 1200 and 390 px); print uses light palette under dark scheme; empty folder exit 1; axe 0 |
| T3  | S6, S7, S8     | inline | done   | aef38c5 · 10 RED→GREEN widget tests (31 total); Chrome at 320x256: header and composer inside the viewport, focus in textarea on open, Escape closes and returns focus to launcher, focus kept after Send, axe 0                       |
| T4  | S1–S8          | inline | done   | aef38c5 · failing QA scenarios re-run with real DeepSeek and Chrome (see T1-T3); go vet, go test -race, widget typecheck/format/tests pass                                                                                             |

## Log

- L1 (2026-12-02, user): "Si" (to: "¿Subo los dos commits a `main` y empiezo por los arreglos del dashboard y del widget?")
- L2 (2026-12-02) Findings come from the five-agent QA: dashboard report (bad key exit 0 overwrote a good dashboard, positive-only course failed, no print styles, 300-char names overflow, empty data dir silent), widget report (400% zoom clipped, no focus management, no Escape, no timeout).
- L3 (2026-12-02) Out of scope and still open: host html{font-size} shrinking the widget (rem units), JSONL corruption handling, rating question skipped, admin bare token, events auth. Timeout is 30 s (CHAT_TIMEOUT_MS), an assumption.
