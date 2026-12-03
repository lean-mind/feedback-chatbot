# Desplegar en Coolify (DigitalOcean)

1. **New resource › Application** desde `lean-mind/feedback-chatbot`. Si es privado, usa una deploy
   key o la GitHub App de Coolify.
2. **Build pack / Build strategy:** `Dockerfile`.
   - **Base Directory:** `/`.
   - **Dockerfile Location:** `/Dockerfile`.
   - **Ports Exposes:** `8080`.
3. **Domains:** p. ej. `https://feedback.example.com`. Apunta su registro DNS `A` al droplet.
4. **Environment variables:** `LLM_API_KEY`, `ALLOWED_ORIGINS`, `ADMIN_TOKEN` y,
   opcionalmente, `LLM_MODEL` y `RATE_LIMIT_PER_MINUTE`. Marca `LLM_API_KEY` y
   `ADMIN_TOKEN` como **Build time: Not available during build**: la imagen no las necesita.
5. **Configuration › Persistent Storage › Add › Volume Mount**, con **Destination Path** `/data`.
   Sin él, cada redeploy borra los informes.
6. **Healthcheck:** la imagen no trae `curl`, así que no uses el tipo HTTP. O dejas desactivado
   el health check del panel (Coolify usa entonces el `HEALTHCHECK` del Dockerfile), o eliges el
   tipo **CMD** con el comando `/sirvi-feedback healthcheck`.
7. **Deploy**, comprueba `https://feedback.example.com/healthz` e incrusta el widget.

A tener en cuenta:

- El límite de peticiones es **por IP**: en un aula o una oficina todos los alumnos comparten
  IP y pueden agotarlo. Ajusta `RATE_LIMIT_PER_MINUTE` según el uso real.
- `POST /api/feedback/events` no lleva autenticación, y no puede llevarla: lo llama el navegador
  del alumno y cualquier secreto que viajara en el widget sería público. Quien conozca la URL
  puede falsear `invitation-shown`, `invitation-dismissed` y `chat-opened`, limitado por IP.
  `conversation-started` y `conversation-completed` los registra el servidor, y los informes y
  las notas no se ven afectados: trata esas tres cifras del embudo como orientativas.
- `reports.jsonl` sirve para una sola instancia. Antes de tener varias réplicas, pasa el
  almacenamiento a una base de datos (implementando `feedback.ReportStore`).
- Si hay Cloudflare u otro proxy delante de Coolify, la última entrada de `X-Forwarded-For` es
  ese proxy y no el alumno, así que el límite por IP sería compartido. Ajusta `clientIP` en
  `server/internal/httpapi/handler.go` antes de activarlo.
