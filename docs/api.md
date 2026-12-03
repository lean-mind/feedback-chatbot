# API

| Método | Ruta                                  | Descripción                                                                                                                                                                                                        |
| ------ | ------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `POST` | `/api/feedback/chat`                  | `{ context, messages }` → `{ reply, feedback, conversationComplete }`. CORS limitado a `ALLOWED_ORIGINS` y límite de peticiones por IP.                                                                            |
| `POST` | `/api/feedback/events`                | Evento de uso del widget: `{ type, courseId, learnerId, moment, moduleId?, conversationId? }` → `204`. CORS y límite propio por IP.                                                                                |
| `GET`  | `/api/feedback/reports?courseId=`     | Informes (el último de cada conversación) en JSON. Requiere `Authorization: Bearer $ADMIN_TOKEN` (un token sin `Bearer` se rechaza; las respuestas llevan `Cache-Control: no-store`); sin `ADMIN_TOKEN` no existe. |
| `GET`  | `/api/feedback/reports.csv?courseId=` | Los mismos informes en CSV, una fila por elemento. Mismo token.                                                                                                                                                    |
| `GET`  | `/api/feedback/events?courseId=`      | Eventos de uso en JSON. Mismo token.                                                                                                                                                                               |
| `GET`  | `/api/feedback/events.csv?courseId=`  | Eventos de uso en CSV. Mismo token.                                                                                                                                                                                |
| `GET`  | `/healthz`                            | Estado del servicio: `{"status":"ok"}`.                                                                                                                                                                            |
| `GET`  | `/widget/sirvi-feedback.js`           | Bundle del widget.                                                                                                                                                                                                 |

Errores del chat: `400 invalid-request`, `403 origin-not-allowed`, `413 request-too-large`,
`429 rate-limited` (con la cabecera `Retry-After`, en segundos), `502 upstream` (key no válida, sin saldo o ID de modelo incorrecto) y
`502 invalid-model-output` (el modelo no respondió con el JSON esperado ni tras un reintento).

Descargar los CSV de un servidor en marcha (necesita que arrancara con `ADMIN_TOKEN`; sin él,
estas rutas responden `404`):

```bash
curl -H "Authorization: Bearer $ADMIN_TOKEN" -o informes.csv \
  "https://feedback.example.com/api/feedback/reports.csv?courseId=agentes-java"
```
