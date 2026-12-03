# Contribuir

## Primer arranque

1. Instala Go (versión de `server/go.mod`) y Node 24 (`.nvmrc`).
2. `npm run setup` (una vez) y `npm run dev`.
3. Abre `http://127.0.0.1:5180`. Sin `LLM_API_KEY` responde un modelo falso; para uno real copia `.env.example` a `.env`.

Todo se lanza con scripts de `npm` desde la raíz, también en Windows. En Unix, `make setup|dev|check|check-race` son atajos a esos mismos scripts.

## Antes de subir cambios

`npm run check` (go vet, go test, formato, tipos y tests del widget). `npm run check:race` añade el detector de carreras; en Windows necesita un compilador de C.

## Reglas del proyecto

- Las reglas de cada parte están en las skills de `.agents/skills/` (servidor Go hexagonal, sistema de diseño, contrato público del widget). `.claude/skills` y `.codex/skills` apuntan ahí.
- Tests primero. Commits convencionales, sin atribuciones de IA.
- El contrato público del widget (atributos, eventos, `window.SirviFeedback`, `--sirvi-*`, formato de las peticiones) no se rompe: ver la skill `widget-public-contract`.

## Notas para Windows

- `.gitattributes` fuerza finales de línea LF; no hace falta configurar `core.autocrlf`.
- Las carpetas de skills de los agentes son enlaces simbólicos: para que se creen bien activa el Modo desarrollador y `git config core.symlinks true`. Sin ellos Git deja ficheros de texto con la ruta; el proyecto funciona igual, solo los agentes no ven las skills.
