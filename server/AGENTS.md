# Instrucciones para agentes: servidor Go

Módulo `github.com/lean-mind/feedback-chatbot/server`. Arquitectura hexagonal, **solo librería estándar**: no añadas dependencias a `go.mod`.

**Antes de tocar nada, lee la skill [`go-hexagonal-server`](../.agents/skills/go-hexagonal-server/SKILL.md).** Tiene las capas, qué paquete puede importar a cuál y cómo añadir un puerto, un adaptador o una variable. Si el cambio afecta a lo que envía el widget, lee también [`widget-public-contract`](../.agents/skills/widget-public-contract/SKILL.md).

## Cómo trabajar aquí

- Tests primero: observa el test fallar antes de implementar. Cada regla del dominio tiene el suyo, con sus casos límite.
- El dominio (`internal/feedback`) no importa adaptadores. La conexión de piezas vive solo en `cmd/` e `internal/composition`.
- Los widgets ya desplegados no se actualizan: el servidor tiene que seguir aceptando lo que envían hoy.
- Los datos de alumnos (mensajes, informes, `learnerId`) no van a logs, ficheros del repo ni commits. Nunca escribas una API key.
- Un cambio en la API, una variable de entorno o un adaptador se documenta en el mismo commit: [`docs/api.md`](../docs/api.md), [`docs/configuracion.md`](../docs/configuracion.md), [`docs/almacenamiento-y-notion.md`](../docs/almacenamiento-y-notion.md).

## Comandos

Desde la raíz del repo (también en Windows; no uses `make` ni scripts bash):

```bash
npm run check        # go vet, go test, y las comprobaciones del widget
npm run check:race   # go test -race
go -C server test ./internal/feedback/...   # un paquete mientras iteras
```

`npm run check` tiene que pasar antes de dar el trabajo por terminado.
