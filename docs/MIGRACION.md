# Migración de `sirvi-feedback` a su propio repositorio

> **Registro histórico.** La migración ya se hizo: el módulo vive en `lean-mind/feedback-chatbot`.
> Las rutas `sirvi-feedback/…` de este documento corresponden al repositorio del curso de entonces.

Hoy `sirvi-feedback/` vive dentro de `lean-mind/curso-desarrollo-de-agentes-practico`, pero ya
está preparado para salir: no importa nada del curso y el curso no importa nada suyo. Este
documento explica cómo separarlo sin perder historial, datos ni servicio.

## Resumen

| Paso                          | Dónde          | Resultado                                             |
| ----------------------------- | -------------- | ----------------------------------------------------- |
| 1. Decidir el historial       | —              | `subtree split` (recomendado) o `filter-repo`         |
| 2. Crear el repositorio nuevo | GitHub         | `lean-mind/feedback-chatbot` con el historial         |
| 3. Ajustar el repo nuevo      | repo nuevo     | raíz limpia, CI, licencia, versión `v0.1.0`           |
| 4. Mover el despliegue        | Coolify        | misma app, nueva fuente, **sin perder `/data`**       |
| 5. Limpiar el repo del curso  | repo del curso | se borra `sirvi-feedback/`; el curso solo lo incrusta |
| 6. Comprobar                  | ambos          | checklist final                                       |

## Qué se mueve y qué se queda

| Se va al repo nuevo                          | Se queda en el repo del curso                                             |
| -------------------------------------------- | ------------------------------------------------------------------------- |
| `sirvi-feedback/server/`                     | `frontend/index.html`: `<script>` + `<sirvi-feedback>`                    |
| `sirvi-feedback/widget/`                     | `frontend/src/App.vue`: llamada a `window.SirviFeedback?.moduleCompleted` |
| `sirvi-feedback/docs/`                       | `frontend/src/vite-env.d.ts`: tipo de `window.SirviFeedback`              |
| `sirvi-feedback/Dockerfile`, `.dockerignore` | `frontend/vite/chatbot-feedback-url.ts` y su test                         |
| `sirvi-feedback/README.md`                   | `frontend/vite.config.ts`: proxy de `/widget` y `/api/feedback`           |
|                                              | `frontend/.env.example`: `CHATBOT_FEEDBACK_URL`, `FEEDBACK_SERVER_URL`    |
|                                              | `frontend/src/App.test.ts`: test del contrato con el widget               |

## El contrato entre los dos repos

Después de la separación, esto es lo único que los une. Cualquier cambio que lo rompa es un
cambio de versión mayor del widget y hay que coordinarlo con el curso.

| Pieza          | Contrato                                                                             |
| -------------- | ------------------------------------------------------------------------------------ |
| Script         | `GET <servidor>/widget/sirvi-feedback.js`                                            |
| Etiqueta       | `<sirvi-feedback course-id course-name endpoint theme>`                              |
| API JS         | `window.SirviFeedback.moduleCompleted({ id, name? })`, `window.SirviFeedback.open()` |
| Eventos        | `sirvi-feedback:module-completed`, `sirvi-feedback:open` (en `window`)               |
| API HTTP       | `POST /api/feedback/chat`, `GET /api/feedback/reports`, `GET /healthz`               |
| Estilos        | variables `--sirvi-*` sobrescribibles desde la página                                |
| Almacenamiento | claves `localStorage` `sirvi-feedback:<courseId>:asked:*`                            |

## 1. Decidir el historial

Los ficheros no siempre vivieron en `sirvi-feedback/`. Antes estuvieron en
`frontend/src/components/FeedbackChat/`, `frontend/vite/feedback-*.ts`, `feedback-server/` y
`frontend/src/sirvi-feedback/`. Hay dos opciones:

| Opción                                   | Historial que conserva                                               | Coste                                     |
| ---------------------------------------- | -------------------------------------------------------------------- | ----------------------------------------- |
| **A. `git subtree split`** (recomendada) | Desde el commit que creó `sirvi-feedback/`                           | Viene con Git, un comando                 |
| B. `git filter-repo`                     | También la etapa `feedback-server/` y `frontend/src/sirvi-feedback/` | Instalar `git-filter-repo` y mapear rutas |

La opción A pierde la historia del PoC, pero esa historia sigue en el repo del curso. Si nadie
necesita hacer `git blame` de aquella fase, no compensa la B.

## 2. Crear el repositorio nuevo

### Opción A: `git subtree split`

Hazlo desde una rama con `sirvi-feedback/` ya integrada en la rama principal del curso
(`labs`), para que el split salga de la versión aprobada.

```bash
cd curso-desarrollo-de-agentes-practico
git switch labs && git pull
git subtree split --prefix=sirvi-feedback -b sirvi-feedback-split

# Crea lean-mind/feedback-chatbot vacío en GitHub (sin README ni licencia) y después:
git push git@github.com:lean-mind/feedback-chatbot.git sirvi-feedback-split:main
git branch -D sirvi-feedback-split
```

### Opción B: `git filter-repo`

Trabaja siempre sobre un clon nuevo: `filter-repo` reescribe el historial.

```bash
git clone --no-local curso-desarrollo-de-agentes-practico sirvi-feedback
cd sirvi-feedback
git filter-repo \
  --path sirvi-feedback/ \
  --path feedback-server/ \
  --path frontend/src/sirvi-feedback/ \
  --path frontend/vite.widget.config.ts \
  --path-rename sirvi-feedback/: \
  --path-rename feedback-server/:server/ \
  --path-rename frontend/src/sirvi-feedback/:widget/src/ \
  --path-rename frontend/vite.widget.config.ts:widget/vite.config.ts
git remote add origin git@github.com:lean-mind/feedback-chatbot.git
git push -u origin main
```

Revisa el resultado con `git log --stat` antes de hacer push: los commits antiguos no
compilarán solos, porque dependían de ficheros del curso. Confirma la sintaxis de
`--path-rename` (sobre todo el destino vacío, que mueve a la raíz) con
`git filter-repo --help` de la versión que instales.

## 3. Ajustar el repo nuevo

En el repo nuevo, `sirvi-feedback/` pasa a ser la raíz. Pendientes:

- [ ] **Configuración duplicada:** existen `.prettierrc.json` y `widget/.prettierrc.json`
      idénticos. Deja solo el de la raíz.
- [ ] **`.gitignore` de raíz** con `node_modules/`, `dist/`, `.env`, `.env.local`,
      `server/.data/`. Hoy cada subcarpeta trae el suyo y no hay uno común.
- [ ] **README:** quita la nota «This directory is self-contained…» y la ruta
      `/sirvi-feedback` de Coolify; enlaza `docs/index.html` como portada.
- [ ] **Docs:** en `docs/guia-conectar-modelo.html` y `docs/index.html`, cambia las rutas
      `sirvi-feedback/server/...` por `server/...`.
- [ ] **CI** (GitHub Actions), un job por pieza más la imagen: - `server`: `go vet ./...` y `go test -race ./...` - `widget`: `npm ci`, `npm run typecheck`, `npm run format:check`, `npm test`,
      `npm run build` - `docker build .`
- [ ] **Versión:** etiqueta `v0.1.0` y apunta en `CHANGELOG.md` los cambios del contrato.
- [ ] **Licencia y propietarios:** `LICENSE` (o privado) y `CODEOWNERS`.
- [ ] **Dependabot o Renovate** para Go, npm y las imágenes base del Dockerfile
      (`node:24-alpine`, `golang:1.27-alpine`, `distroless/static-debian12`).
- [x] **Módulo Go:** ya se llama `github.com/lean-mind/feedback-chatbot/server`, para que
      `go install` funcione desde el repositorio nuevo.
- [x] **Documentos de seguimiento (`odd/`)**: ya viajan dentro del módulo (`odd/tasks/`). Las
      rutas con prefijo `sirvi-feedback/` son la raíz del repo nuevo y los hashes de commit
      son del repositorio del curso, anteriores al `subtree split`.

## 4. Mover el despliegue (Coolify)

Lo más seguro es **reutilizar la misma aplicación** de Coolify, cambiando solo la fuente:

1. Antes de tocar nada, haz una copia de los informes:
   ```bash
   curl -H "Authorization: Bearer $ADMIN_TOKEN" \
     https://feedback.example.com/api/feedback/reports > reports-backup.json
   ```
2. En la aplicación: cambia el repositorio a `lean-mind/feedback-chatbot`, la rama a `main` y
   **Base Directory** de `/sirvi-feedback` a `/`. **Dockerfile Location** sigue siendo
   `/Dockerfile`.
3. No toques **Persistent Storage**: el volumen de `/data` es el mismo y los informes siguen ahí.
4. Variables de entorno: no cambian.
5. Despliega y comprueba `/healthz`, el widget y un `GET /api/feedback/reports`.

Si prefieres crear una aplicación nueva, copia `reports.jsonl` del volumen antiguo al nuevo
antes de borrar la vieja, o perderás el feedback recogido. Mantén el mismo dominio: es la URL
que los cursos tienen incrustada.

## 5. Limpiar el repo del curso

Cuando el servicio desplegado ya sale del repo nuevo:

```bash
git switch -c chore/remove-sirvi-feedback-module
git rm -r sirvi-feedback
```

Después:

- [ ] **Producción:** define `CHATBOT_FEEDBACK_URL=https://feedback.example.com` en el build
      del curso. Vacía solo funciona si un proxy sirve `/widget` y `/api/feedback` en el mismo
      dominio que la app.
- [ ] **Desarrollo local:** quien trabaje en el curso tiene dos caminos: - apuntar a un servidor ya desplegado, por ejemplo uno de staging:
      `CHATBOT_FEEDBACK_URL=https://feedback-staging.example.com` (su `ALLOWED_ORIGINS`
      debe incluir `http://127.0.0.1:5173`); - o clonar `sirvi-feedback` al lado y arrancarlo; el proxy de Vite
      (`FEEDBACK_SERVER_URL`, por defecto `http://127.0.0.1:8080`) hace el resto.
- [ ] **Docs del curso:** cambia los enlaces a `sirvi-feedback/README.md` en
      `frontend/vite.config.ts` y `frontend/index.html` por la URL del repo nuevo.
- [ ] **Se queda** el test `App.test.ts` que comprueba que la app llama a `moduleCompleted`:
      protege el contrato desde el lado del curso.
- [ ] Borra la imagen local `sirvi-feedback:local` y `frontend/dist-widget/` si siguen ahí.

## 6. Checklist final

- [ ] `git log` del repo nuevo muestra el historial esperado.
- [ ] CI en verde en el repo nuevo (server, widget, imagen).
- [ ] Coolify despliega desde el repo nuevo; `/healthz` responde `{"status":"ok"}`.
- [ ] `GET /api/feedback/reports` devuelve los informes anteriores (no se perdió `/data`).
- [ ] El curso carga el widget desde la URL de producción y la invitación aparece.
- [ ] Al cambiar de módulo en el curso, aparece la invitación del módulo terminado.
- [ ] Una conversación real termina con «Feedback registrado» y el informe aparece en
      `reports`.
- [ ] El repo del curso ya no contiene `sirvi-feedback/` y su CI sigue en verde.

## Cosas a tener en cuenta

- **Secretos:** `LLM_API_KEY` y `ADMIN_TOKEN` viven solo en Coolify. Comprueba que no
  haya ningún `.env` con valores reales en ninguno de los dos repos antes de hacer push.
- **Caché del widget:** el servidor manda `Cache-Control: public, max-age=300`. Tras un
  despliegue, los alumnos pueden tardar hasta 5 minutos en recibir la nueva versión. Si algún
  día hay un cambio incompatible, publica el bundle en una ruta versionada (por ejemplo
  `/widget/v2/sirvi-feedback.js`) en vez de sustituirlo.
- **Compatibilidad hacia atrás:** varios cursos pueden incrustar el widget a la vez. No
  renombres atributos, eventos ni rutas HTTP sin mantener los antiguos durante una
  transición.
- **`ALLOWED_ORIGINS`:** cada curso nuevo que lo incruste debe añadirse ahí. Es el primer
  sospechoso si un curso nuevo recibe `403`.
- **CSP de los cursos:** si un curso tiene Content Security Policy, debe permitir el dominio
  del servidor en `script-src` y `connect-src`.
- **`localStorage`:** las marcas de «ya preguntado» dependen del dominio del curso y del
  `course-id`. Cambiar cualquiera de los dos vuelve a mostrar las invitaciones.
- **Una sola instancia:** mientras los informes vayan a `reports.jsonl`, no escales a varias
  réplicas. Si hace falta, implementa otro `feedback.ReportStore` (por ejemplo, Postgres) antes.
- **Proxy delante de Coolify:** con Cloudflare delante, el límite por IP vería la IP de
  Cloudflare. Ajusta `clientIP` en `server/internal/httpapi/handler.go` antes de activarlo.
- **Publicar el widget en npm** (opcional, más adelante): permitiría instalarlo como
  dependencia y empaquetarlo con cada curso, a cambio de que cada curso tenga que actualizar
  la versión. Para empezar, servirlo desde el servidor es más simple.
