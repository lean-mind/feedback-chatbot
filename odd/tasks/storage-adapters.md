# Storage adapters: choose where the feedback is kept

Objective: let the Go server keep reports (and events) in an adapter chosen by configuration: JSON Lines (today), CSV, or Notion. No Postgres.
Branch: feat/storage-adapters. Delivery: ask-on-risk. Runner: `go test -race ./...` from `server/`.

## Specs

- S1 The user wants the Go backend to have a hexagonal approach, above all for ports and adapters, "poder bien elegir el adaptador que quiero para sacar los datos, si guardarlos en un postgress, o un csv, o integrarme a notion". Decision: "vale no pongamos postgress en el mapa". So the adapters are JSON Lines, CSV and Notion.
- S2 The adapter is chosen by configuration (environment variables read in `internal/config`), not by code. Default stays JSON Lines in `DATA_DIR`, so every existing deployment keeps working with no change and its `reports.jsonl` / `events.jsonl` keep being read.
- S3 One place builds the adapters from the configuration and `cmd/sirvi-feedback`, `cmd/export` and `cmd/synthesize` all use it (today each one builds the JSONL files by hand).
- S4 Every adapter passes the same contract test suite (the rule of the port: a report saved again for the same `conversationId` replaces the earlier one, keeping its first position; list by course; empty list is not nil; all fields round-trip).
- S5 Standard library only: no `require` in `go.mod`. Notion is spoken to through its HTTP API with `net/http`.
- S6 Reports can go to JSON Lines, CSV or Notion. Events (many, small) can go to JSON Lines or CSV only. Assumption (not asked): Notion is a poor home for events (about 3 requests per second, slow listing), so it is refused with a clear message.
- S7 Docs updated in the same change: README configuration table, `docs/index.html`, the `go-hexagonal-server` skill (layers table and the wiring rule).
- S8 The Notion adapter is checked against a fake of the Notion API only (no token available). This is disclosed, not hidden.
- S9 The user wants export to ask what and where: "estaria bien que a la hora de exportar te pregunte a que o a donde". Interpretation (assumption): `npm run export` / `make export` asks, on a terminal, WHAT to export (reports, events, both) and WHERE (CSV files for a spreadsheet as today, a JSON Lines copy, or the Notion database for reports). With flags or without a terminal it never asks and behaves as today (CSV files, both), so scripts keep working. Exporting to Notion uploads the existing reports, which is also how data moves to another store.

## Tasks

| ID  | Specs          | Route  | Status | Evidence                                                                                                                                                                                                                                                                                                                                                        |
| --- | -------------- | ------ | ------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| T1  | S2 S3 S4       | inline | done   | e49e35f: storagetest contract (JSONL passes; mutation check broke dedup and failed it), config.LoadStorage (REPORTS_STORE, EVENTS_STORE), internal/composition, 3 cmds use it; export output byte-identical to main (all and -course)                                                                                                                           |
| T2  | S1 S4 S6       | inline | done   | 4711bff: internal/storage/csvfile (reports.csv one row per conversation + data JSON column, events.csv), passes the contract, formulas neutralised in readable cells, damaged file quarantined with an untouched copy; real run: server with REPORTS_STORE=csv EVENTS_STORE=csv stored a chat and export read it back                                           |
| T3  | S1 S4 S5 S6 S8 | inline | done   | dd47608: internal/storage/notion (stdlib net/http, Notion-Version 2022-06-28, upsert by conversation, chunked Data column, retries with Retry-After, schema check at start), passes the contract against a fake of the Notion API that enforces the real limits; mutation check on the chunk size failed the suite; go.mod still has no require; gitleaks clean |
| T4  | S7             | inline | done   | README (table of stores, Notion setup, how to add an adapter, config table, structure), docs/index.html, go-hexagonal-server skill (layers and wiring rule), .env.example                                                                                                                                                                                       |
| T5  | S9             | inline | done   | 9340184: cmd/export asks where (csv, jsonl, notion) and what on a terminal; -to and -what flags; no terminal means no questions; export.Copy and composition.OpenDestination; IsTerminal rules out /dev/null; npm run export goes through cmd/dev (.env and stdin); real runs on a pty for CSV, JSONL, repeat refusal and /dev/null                             |

## Log

- L1 (2026-12-03, user): "Vale... a ver, una cosa, el backend de Go me gustaria que tuviera un enfoque de arquitectura hexagonal, sobre todo para el ports adapter, porque me gustaria poder bien elegir el adaptador que queiro para sacar los datos, si guardarlos en un postgress, o un csv, o integrarme a notion"
- L2 (2026-12-03, user): "vale no pongamos postgress en el mapa" (answer to: accept pgx as the one external dependency, or CSV and Notion first with no dependencies).
- L3 (2026-12-03) Findings: ports `ReportStore`/`EventStore` already live in `internal/feedback`; `export` and `insights` already depend only on ports; the three commands each build `storage.NewJSONL*` by hand. JSONL `List` dedups by `conversationId` (latest wins, first position).

- L4 (2026-12-03) T1 done. Risk: item 3 (new optional env vars REPORTS_STORE and EVENTS_STORE; defaults keep today behavior), none removed.

- L5 (2026-12-03) T2 finding: in CSV an open quote (write cut by a crash) swallows the rows after it, unlike JSONL where one bad line is isolated. Fix: before writing, a damaged file is copied untouched to <name>.damaged-<time> and rewritten with the readable rows. Risk: none new (adapter is opt-in).

- L6 (2026-12-03) T3 notes. (1) Written before its tests, then validated by the fake and a mutation check (not strict test-first). (2) Notion 2025-09-03 deprecates database_id endpoints in favour of data sources; the adapter pins 2022-06-28, which documents the endpoints it uses. (3) Never run against real Notion: no token. (4) A failed report save fails the student turn today for every store (service.Reply); with Notion it is more likely. Retries are bounded; an outbox is left as a decision for the user. Risk: item 3 (new optional env vars) and item 2 (a token and student data sent to a third party, opt-in).

- L7 (2026-12-03, user): "pero estaria bien que a la hora de exportar te pregunte a que o a donde"

- L8 (2026-12-03) T5 finding: stat mode ModeCharDevice is true for /dev/null, so a CI with stdin </dev/null was taken for a terminal and prompted. cli.IsTerminal rules out the null device; it also fixes dev setup and the dashboard auto-open. Notion export path tested against a fake only. Risk: item 3 (npm run export changes: asks on a terminal; flags and non-terminal behaviour keep the old output).

- L9 (2026-12-03, user): "quita lo del reports a notion". The Notion report store (REPORTS_STORE=notion) and the export destination `-to notion` were removed: Notion now only receives the synthesis (see notion-course-feedback). S6/T3 are superseded for Notion; the contract, composition, CSV and interactive export stay. The package moved to internal/notion.
