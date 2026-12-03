# API

| Método | Ruta                                  | Descripción                                                                                                                                                                                                        |
| ------ | ------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `POST` | `/api/feedback/chat`                  | `{ context, messages }` → `{ reply, feedback, conversationComplete }`. CORS limitado a `ALLOWED_ORIGINS` y límite de peticiones por IP.                                                                            |
| `POST` | `/api/feedback/events`                | Evento de uso del widget: `{ type, courseId, learnerId, moment, moduleId?, conversationId? }` → `204`. CORS y límite propio por IP.                                                                                |
| `GET`  | `/api/feedback/reports?courseId=`     | Informes (el último de cada conversación) en JSON. Requiere `Authorization: Bearer $ADMIN_TOKEN` (un token sin `Bearer` se rechaza; las respuestas llevan `Cache-Control: no-store`); sin `ADMIN_TOKEN` no existe. |
| `GET`  | `/api/feedback/reports.csv?courseId=` | Los mismos informes en CSV, una fila por elemento. Mismo token.                                                                                                                                                    |
| `GET`  | `/api/feedback/events?courseId=`      | Eventos de uso en JSON. Mismo token.                                                                                                                                                                               |
| `GET`  | `/api/feedback/events.csv?courseId=`  | Eventos de uso en CSV. Mismo token.                                                                                                                                                                                |
| `GET`  | `/dashboard`                          | **Página para usar el dashboard desde el navegador**: pegas el `ADMIN_TOKEN`, generas, ves el estado y el dashboard. No lleva datos ni exige token (solo existe con `ADMIN_TOKEN`); el token se envía en una cabecera a los endpoints de abajo, nunca en la URL. |
| `POST` | `/api/feedback/dashboard`             | Genera un dashboard nuevo **en segundo plano** (la síntesis tarda minutos y gasta llamadas al modelo). Responde `202 {"state":"running"}`; si ya hay una en marcha, no lanza otra. Mismo token. |
| `GET`  | `/api/feedback/dashboard/status`      | `{"state":"none\|running\|ready\|failed","generatedAt"?,"error"?}`. `error` es un código: `no-feedback`, `synthesis-failed` o `internal`. Mismo token. |
| `GET`  | `/api/feedback/dashboard`             | El último `dashboard.html` generado (`404 no-dashboard` si aún no hay). Mismo token. |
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

**Desde el navegador:** abre `https://feedback.example.com/dashboard`, pega el `ADMIN_TOKEN` y
pulsa «Generar dashboard nuevo». El token se queda solo en esa pestaña (`sessionStorage`) y el
dashboard se muestra aislado en un marco, que no puede leerlo.

**Con `curl`** (necesita `ADMIN_TOKEN`, y el servidor ya tiene la key del modelo):

```bash
curl -X POST -H "Authorization: Bearer $ADMIN_TOKEN" https://feedback.example.com/api/feedback/dashboard
curl -H "Authorization: Bearer $ADMIN_TOKEN" https://feedback.example.com/api/feedback/dashboard/status
curl -H "Authorization: Bearer $ADMIN_TOKEN" -o dashboard.html https://feedback.example.com/api/feedback/dashboard
```

Repite el segundo hasta que `state` sea `ready`. El navegador no puede abrir el tercero
directamente (el token va en una cabecera): usa la página `/dashboard`, o descarga el fichero y ábrelo. Si la síntesis falla, la
página anterior se conserva. El resultado se guarda en `DATA_DIR/dashboard/` (el volumen
persistente), así que sobrevive a un redeploy.
