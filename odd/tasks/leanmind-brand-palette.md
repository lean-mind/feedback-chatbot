# LeanMind brand palette (teal) for the brand-ui-system skill, the widget and the pages

Objective: make the `brand-ui-system` skill, and every page that follows it, use the official LeanMind brandboard palette. Branch: `fix/leanmind-brand-palette` · Delivery: ask-on-risk · Runners: `go test -race ./...` (server/), `npm test` (widget/).

## Specs

- S1 User (verbatim): "La Skill de brand ui tiene que seguir estos colores /Users/ruben/leanmind/curso-desarrollo-de-agentes-practico/.github/skills/brand-ui-system/references/tokens.md"
- S2 The skill's `references/tokens.md` and `SKILL.md` carry the official values (teal primary `#3AB2C1`/`#06707E`, charcoal/cream surfaces, `#FBD84B` highlight, emerald success) under the repo's `--sirvi-*` names; the previous violet palette goes away.
- S3 The widget (`tokens.css`), the shared token block of the five pages (docs ×3, widget demo, dashboard template) and the pieces that use them follow the same values. The public `--sirvi-*` names do not change (widget-public-contract).
- S4 The official rules hold: yellow is never a text colour, control borders use `border-strong`, the font is the official sans stack (Helvetica Neue, Helvetica, Arial), the brandboard has no error colour so `--sirvi-error` stays an extension chosen for AA.
- S5 (assumption) `teal`/`teal-soft` docs-only tokens disappear because the accent is now teal; the server box in the diagram is restyled with neutral tokens.

## Tasks

| ID  | Specs      | Route  | Status | Evidence                                                                                                                                                                          |
| --- | ---------- | ------ | ------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| T1  | S1, S2, S4 | inline | done   | feat: align the brand-ui-system skill… · references/tokens.md rewritten from the official file, SKILL.md identity and rules (yellow never text, border-strong, font, accent-text) |
| T2  | S3, S4, S5 | inline | done   | 7c3ebe4 · widget tokens, shared block in 5 pages (identical, tested), highlight no longer text, teal box → server box, Helvetica Neue stack, error #ff9b9b/#b91c1c                |
| T3  | S1–S5      | inline | done   | 7c3ebe4 · pairs recomputed (match the official table), axe 0 in dark/light/mobile on 4 pages + dashboard + widget demo, screenshots checked, go/widget tests pass                 |

## Log

- L1 (2026-12-03, user): "La Skill de brand ui tiene que seguir estos colores /Users/ruben/leanmind/curso-desarrollo-de-agentes-practico/.github/skills/brand-ui-system/references/tokens.md"
- L2 (2026-12-03) The file is the LeanMind-brandboard version (teal). The palette applied on 2026-12-02 came from an older copy of the course skill under orca/workspaces (violet `#635BFF`, Inter): it was not the current one.
- L3 (2026-12-03) While verifying, axe flagged old pages (scrollable <pre> and tables not focusable): fixed in docs/index.html and docs/guia-conectar-modelo.html as in integracion.html. The `inter` ignore saved in .impeccable/config.json is no longer needed.
