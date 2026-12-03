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
6. **Healthcheck:** **desactiva el health check del panel** (pestaña *Healthcheck*). Coolify usa
   entonces el `HEALTHCHECK` del Dockerfile, que no necesita shell. La imagen no trae `curl` ni
   `/bin/sh`, así que no sirven ni el tipo HTTP ni *Container command*: en Coolify v4.7.10 este
   último ejecuta el comando con `/bin/sh` y falla con `exec: "/bin/sh": stat /bin/sh: no such
   file or directory`, dejando el contenedor «unhealthy» aunque el servidor esté en marcha.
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

## La imagen también se publica en GHCR

Cada push a `main` que pasa el CI publica la imagen en `ghcr.io/lean-mind/feedback-chatbot`, con las etiquetas `latest` y el SHA del commit. Con el repositorio privado, el paquete también lo es. Coolify sigue construyendo el `Dockerfile` por su cuenta: la imagen publicada sirve para fijar una versión (`:<sha>`) o volver atrás sin recompilar. Para desplegarla en vez de construirla, el servidor necesita un `docker login ghcr.io` con un token de GitHub con permiso `read:packages`.

## Despliegue automático desde el CI

Con el repositorio conectado por deploy key, GitHub no puede avisar a Coolify, así que un push a
`main` **no** despliega solo. El job `deploy` del CI lo pide al final, y solo si los tests, el
smoke test y la publicación de la imagen pasaron.

1. En la aplicación de Coolify, pestaña **Webhooks**, copia la URL de **Deploy Webhook**
   (`https://TU-COOLIFY/api/v1/deploy?uuid=...`).
2. En Coolify, **Keys & Tokens → API tokens**, crea un token con permiso de despliegue (`deploy`)
   y cópialo; solo se ve una vez.
3. En GitHub, repo → **Settings → Secrets and variables → Actions → New repository secret**:
   - `COOLIFY_DEPLOY_WEBHOOK`: la URL del paso 1.
   - `COOLIFY_TOKEN`: el token del paso 2.

Si falta alguno de los dos, el job avisa y no despliega (el CI no falla). Si Coolify responde con
error, el job falla y se ve en la pestaña *Actions*. Para desplegar a mano sigue valiendo
**Redeploy** en el panel.
