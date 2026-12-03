# Feedback Chatbot

Chatbot de feedback para cursos online, con la mascota de Sirviendo Código. Cualquier web de un
curso incrusta el Web Component `<sirvi-feedback>`; un pequeño servidor en Go guarda la API key
del modelo (DeepSeek por defecto), habla con él, almacena el feedback estructurado y sirve el bundle del
widget.

## Empieza aquí

Necesitas [Go](https://go.dev/dl/) (la versión de `server/go.mod`) y Node 24 (`.nvmrc`). Funciona igual en macOS, Linux y Windows: no hace falta `make` ni bash.

```bash
npm run setup   # una vez: instala el widget y te pregunta si usar un modelo falso o uno real (API key)
npm run dev     # servidor + demo del widget + modelo falso, todo con un comando
```

Abre la URL que imprime (`http://127.0.0.1:5180`) y pulsa «Terminar el módulo». Sin `LLM_API_KEY` responde un modelo falso con frases enlatadas, para probar el flujo completo sin cuenta; `npm run setup` te pregunta cuál quieres y, si eliges uno real, guarda la clave en `.env` (ignorado por Git); también puedes copiar `.env.example` a `.env` a mano. `Ctrl+C` lo para todo. Antes de subir cambios: `npm run check`. Más detalle en [`CONTRIBUTING.md`](CONTRIBUTING.md).

Documentación (abre los `.html` con doble clic; son autocontenidos):

| Para…                                                                                                                                            | Mira                                                               |
| ------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------ |
| Entender el producto, los diagramas y la arquitectura                                                                                            | [`docs/index.html`](docs/index.html)                               |
| **Integrar el chatbot en la web de un curso** (paso a paso, por tecnología, con solución de problemas y un texto para dárselo a un agente de IA) | [`docs/integracion.html`](docs/integracion.html)                   |
| Conseguir la API key y conectar el modelo                                                                                                        | [`docs/guia-conectar-modelo.html`](docs/guia-conectar-modelo.html) |
| Referencia técnica: API, variables, despliegue, desarrollo                                                                                       | este README                                                        |

> Repositorio: [`lean-mind/feedback-chatbot`](https://github.com/lean-mind/feedback-chatbot).
> No depende de ninguna web de curso: cada curso lo carga con una etiqueta `<script>`, como
> cualquier otra web. El nombre «Sirvi» (la mascota) sigue en la etiqueta `<sirvi-feedback>`, en
> `window.SirviFeedback` y en las variables `--sirvi-*`, que son contrato público.

| Directorio   | Contenido                                                                                                                                                                  |
| ------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `server/`    | Módulo Go (solo librería estándar): API, prompt, adaptador del LLM y almacén de informes.                                                                                  |
| `widget/`    | Custom element de Vue compilado en un único `sirvi-feedback.js`, más una página de demo.                                                                                   |
| `docs/`      | Landing con diagramas, guía de integración, guía para conectar el modelo y registro histórico de la migración.                                                             |
| `odd/`       | Especificaciones y registro de decisiones de cada funcionalidad (`odd/tasks/*.md`).                                                                                        |
| `.agents/`   | Skills para agentes de IA (marca, servidor Go, contrato del widget e integración en otra web). `.claude/`, `.codex/` y `.github/skills/` son symlinks a `.agents/skills/`. |
| `.github/`   | CI (`workflows/ci.yml`): tests del servidor, comprobaciones del widget y build de la imagen.                                                                               |
| `Dockerfile` | Una sola imagen con el servidor y el widget, lista para Coolify.                                                                                                           |

```
página del curso ──<script>──▶ /widget/sirvi-feedback.js
     │
     ├─ <sirvi-feedback> ──POST──▶ /api/feedback/chat ──▶ API de DeepSeek
     │                                  │
     │                                  └─▶ /data/reports.jsonl ◀── GET /api/feedback/reports(.csv) (admin)
     └─ eventos de uso  ──POST──▶ /api/feedback/events ──▶ /data/events.jsonl ◀── GET /api/feedback/events(.csv) (admin)
```

## Incrustar el widget en cualquier curso

```html
<script src="https://feedback.example.com/widget/sirvi-feedback.js" defer></script>
<sirvi-feedback
  endpoint="https://feedback.example.com/api/feedback/chat"
  course-id="agentes-java"
  course-name="Desarrollo de agentes en Java"
></sirvi-feedback>
```

| Atributo      | Obligatorio | Descripción                                                                          |
| ------------- | ----------- | ------------------------------------------------------------------------------------ |
| `course-id`   | sí          | Identificador estable: minúsculas, números y guiones (máx. 64). Agrupa los informes. |
| `course-name` | no          | Nombre que Sirvi usa en la conversación.                                             |
| `endpoint`    | no          | URL del chat. Por defecto, `/api/feedback/chat` en el mismo dominio.                 |
| `theme`       | no          | `light` activa la paleta clara. Oscura por defecto.                                  |

El origen de la página tiene que estar en `ALLOWED_ORIGINS`.

Sirvi invita al alumno automáticamente al empezar el curso. Avísale cuando termine un módulo, o
ábrelo desde un enlace propio:

```js
window.SirviFeedback.moduleCompleted({ id: 'modelos', name: 'Modelos' })
window.SirviFeedback.open()
```

Cada invitación aparece una sola vez por curso y navegador (`localStorage`), aunque el alumno
no la abra ni la descarte.

El `id` de cada módulo sigue la misma regla que `course-id`: minúsculas, números y guiones (máx. 64).
Con otro formato (`'Tema 3'`, `tema_3`) el servidor responde `400 invalid-request`.

Si el alumno tiene un problema, el widget se lo explica según la causa: sin conexión, demasiados
mensajes seguidos (`429`), error del servidor o más de 30 s sin respuesta (la petición se cancela
y puede reintentar). Siempre con un icono ⚠ y `role="alert"`.

Teclado y lector de pantalla: al abrir el chat el foco pasa al cuadro de texto, `Esc` lo cierra y
devuelve el foco al lanzador, y la conversación tiene nombre y dice quién escribe cada mensaje.
Con un zoom del 400 % (320×256) el panel tapa el lanzador para que el cuadro de texto siga a mano.

**Guía completa de integración** (pasos, Vue, React, Angular, WordPress, solución de problemas):
[`docs/integracion.html`](docs/integracion.html). Para que **un agente de IA** lo implemente en la
web de un curso, copia la skill [`integrate-feedback-widget`](.agents/skills/integrate-feedback-widget/SKILL.md)
a ese repositorio, o pásale el texto que hay al final de la guía.

Para adaptar el aspecto, sobrescribe sus variables desde la página (la lista completa está en
`widget/src/tokens.css`):

```css
sirvi-feedback {
  --sirvi-accent: #7c3aed;
  --sirvi-z-index: 1000;
}
```

## API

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

## Datos que se recogen

Sirve para medir las dos caras de la aceptación: **cuánto gusta el curso** (informes) y **cuánto
se usa Sirvi** (eventos). Todo se guarda en el volumen del servidor (`/data`), nunca en un
repositorio: son opiniones de alumnos.

**Identificadores.** El widget genera un `conversationId` nuevo por conversación y un
`learnerId` aleatorio que guarda en `localStorage`. Los dos son UUID y el servidor rechaza
con `400 invalid-request` cualquier otro formato; si un navegador guardaba un `learnerId`
antiguo que no es UUID, el widget lo sustituye por uno nuevo. No contienen nombre, email ni nada personal;
solo permiten unir las conversaciones de un mismo navegador (por ejemplo, lo que esperaba al
empezar frente a lo que opina al acabar un módulo).

**Informes.** En cada turno el modelo puede devolver el feedback acumulado de la conversación.
El servidor lo añade a `reports.jsonl` y, al leer, se queda solo con el **último informe de
cada conversación**, para que una charla larga no cuente varias veces. Campos: curso (`courseId` y
`courseName`), momento, módulo (`moduleId` y `moduleName`), `experienceLevel`, `sentiment`, `satisfaction` (1–5), `summary` y cinco listas
(`expectations`, `concerns`, `highlights`, `painPoints`, `suggestions`) de elementos
`{ "text", "topic" }`.

Un informe **sin ideas y sin nota** (un chat de emojis, un simple adiós) no se guarda, y el
alumno no ve el «Feedback registrado». En una conversación de módulo, Sirvi pide la nota del
1 al 5 **una sola vez**: el servidor le recuerda en cada turno que ya la pidió, y una nota en
palabras («notable») se convierte en número. El informe de un módulo solo recoge ese módulo, y
`experienceLevel` es `unknown` salvo que el alumno diga su experiencia.

Si una línea de `reports.jsonl` o `events.jsonl` no se puede leer (un corte de luz a mitad de
escritura, una edición a mano), el servidor y los comandos la **saltan** y avisan en el log con el
fichero y el número de línea, nunca con su contenido, que es texto de alumnos. El resto de datos
se sigue leyendo, y la siguiente escritura empieza en una línea nueva para no pegarse a la cortada.

**Temas.** Cada elemento lleva uno de esta lista cerrada (`server/internal/feedback/topic.go`):

| Tema            | Qué agrupa                              |
| --------------- | --------------------------------------- |
| `content`       | Lo que cubre el curso                   |
| `pacing`        | Ritmo y tiempo necesario                |
| `difficulty`    | Nivel y requisitos previos              |
| `exercises`     | Labs, retos y práctica                  |
| `explanations`  | Claridad de explicaciones y ejemplos    |
| `tooling`       | Instalación, entorno, herramientas      |
| `applicability` | Uso en el trabajo o en proyectos reales |
| `support`       | Ayuda, dudas, comunidad                 |
| `media`         | Audio, vídeo, diapositivas y materiales |
| `other`         | Lo que no encaja en los anteriores      |

**Eventos de uso (embudo).**

| Evento                   | Quién lo registra | Cuándo                                         |
| ------------------------ | ----------------- | ---------------------------------------------- |
| `invitation-shown`       | widget            | Aparece una invitación (cada vez que se ve).   |
| `invitation-dismissed`   | widget            | El alumno la descarta.                         |
| `chat-opened`            | widget            | Se abre el chat (desde invitación o no).       |
| `conversation-started`   | servidor          | El primer mensaje del alumno recibe respuesta. |
| `conversation-completed` | servidor          | Sirvi cierra la conversación.                  |

Los eventos del widget no bloquean nada: si fallan (sin red, bloqueador de anuncios), el chat
sigue funcionando. `conversation-started` solo se registra cuando el modelo responde.

**CSV sin servidor (pruebas).** Lee los `.jsonl` y escribe los CSV en `.data/exports/`, una
carpeta que git ignora. No necesita el servidor en marcha ni `ADMIN_TOKEN`:

```bash
cd server
go run ./cmd/export                         # .data/exports/reports.csv y events.csv
go run ./cmd/export -course agentes-java    # reports-agentes-java.csv y events-agentes-java.csv
go run ./cmd/export -data /ruta/a/data -out /ruta/salida
```

Cada ejecución sustituye los CSV anteriores. En el servidor desplegado, lo mismo se hace con los
endpoints `.csv` y el token (ver API). Los ficheros se crean con permisos `0640` y el módulo
ignora cualquier `*.csv`, para que unas opiniones de alumnos no acaben en un commit.

**Formato del CSV.** `reports.csv` tiene una fila por elemento (formato largo: `kind`, `topic`, `text` más
los datos del informe; `course_name` y `module_name` van al final), listo para una tabla dinámica por tema. `events.csv` tiene una fila
por evento. Las celdas que empiezan por `=`, `+`, `-` o `@` llevan un `'` delante para que una
hoja de cálculo no las ejecute como fórmulas.

**Dashboard con síntesis (MVP).** Un comando lee los informes, calcula las cifras de cada curso
y pide al modelo un resumen de qué mejorar y qué funciona. Escribe `insights.json` y un
`dashboard.html` autocontenido (se abre con doble clic, sin servidor; un botón arriba cambia entre tema oscuro y claro y recuerda la elección) en `.data/exports/`:

```bash
npm run dashboard                                    # .data/exports/insights.json y dashboard.html
npm run dashboard -- -data /ruta/a/data -out /ruta/salida
```

`npm run dashboard` (antes `synthesize`, que sigue valiendo) imprime la ruta del HTML y, en una terminal, lo abre en el navegador. Lee la clave del `.env` (la que guarda `npm run setup`) o de tu terminal y **se niega a
ejecutarse sin una clave real**: la prosa del dashboard la tiene que escribir un modelo de verdad, nunca el modelo
falso de desarrollo. Sin npm: `cd server && LLM_API_KEY=sk-... go run ./cmd/synthesize`.

- Los números (valoración media, temas, embudo) los calcula el código; el modelo solo redacta.
  Al modelo no le llega ningún `learnerId`.
- El ranking pone primero las medias fiables (al menos 3 valoraciones); las demás se marcan
  con «Pocas valoraciones» y van detrás.
- Usa las mismas variables `LLM_*` que el servidor. Cada ejecución sustituye los ficheros
  anteriores (permisos `0640`).

**Siguientes fases.** `reports.jsonl` y `events.jsonl` sirven para las primeras pruebas, con una
sola instancia. Después:

1. **Postgres:** implementar `feedback.ReportStore` y `feedback.EventStore` con tablas
   `conversations`, `reports` (_upsert_ por `conversation_id`), `report_items` (una fila por
   elemento con su tema) y `events`.
2. **Dashboard:** Metabase sobre Postgres, con satisfacción y sentimiento por curso y módulo,
   temas más repetidos y el embudo de uso.
3. **Síntesis:** un proceso periódico que resuma con el LLM, por curso, qué esperaba la gente y
   qué acabó encontrando.

## Configuración

| Variable                      | Por defecto                                                | Descripción                                                                                                                                       |
| ----------------------------- | ---------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| `LLM_API_KEY`                 | — (obligatoria)                                            | API key del proveedor. Solo en tiempo de ejecución: nunca la expongas en el build.                                                                |
| `ALLOWED_ORIGINS`             | — (obligatoria)                                            | Orígenes de los cursos separados por comas, p. ej. `https://curso.leanmind.es,https://labs.leanmind.es`. `*` permite cualquier web.               |
| `LLM_PROVIDER`                | `deepseek`                                                 | `deepseek` (API de DeepSeek) u `openrouter`.                                                                                                      |
| `LLM_MODEL`                   | `deepseek-flash` (`deepseek/deepseek-chat` con OpenRouter) | Modelo del proveedor. Debe admitir salida JSON (`response_format`).                                                                               |
| `LLM_BASE_URL`                | la del proveedor                                           | Solo para apuntar a otra URL compatible con OpenAI (un proxy, otra región…).                                                                      |
| `ADMIN_TOKEN`                 | vacío                                                      | Activa el endpoint de informes. Usa un valor largo y aleatorio (`openssl rand -hex 32`).                                                          |
| `EVENT_RATE_LIMIT_PER_MINUTE` | `60`                                                       | Eventos de uso por IP y minuto, aparte del límite del chat. `0` lo desactiva.                                                                     |
| `RATE_LIMIT_PER_MINUTE`       | `20`                                                       | Peticiones de chat por IP y minuto. `0` lo desactiva.                                                                                             |
| `TRUST_PROXY`                 | `false` (`true` en la imagen)                              | Toma la IP del cliente de la última entrada de `X-Forwarded-For`. Solo detrás de un proxy inverso.                                                |
| `DATA_DIR`                    | `/data`                                                    | Dónde se escriben `reports.jsonl` y `events.jsonl`. Monta aquí un volumen persistente. Si no se puede escribir, el servidor no arranca y lo dice. |
| `WIDGET_DIR`                  | vacío (`/widget` en la imagen)                             | Sirve el bundle del widget bajo `/widget/`.                                                                                                       |
| `PORT`                        | `8080`                                                     | Puerto de escucha.                                                                                                                                |
| `HOST`                        | vacío (todas)                                              | Dirección de escucha. `npm run dev` la fija a `127.0.0.1`; en producción déjala vacía.                                                            |

### Proveedor del modelo

Por defecto el servidor llama directamente a la API de DeepSeek
(`https://api.deepseek.com/chat/completions`) con `deepseek-flash`. Envía
`thinking: {"type": "disabled"}`, porque el modo de razonamiento viene activado por defecto y
en turnos tan cortos solo añade latencia y coste. La key se crea en
[platform.deepseek.com/api_keys](https://platform.deepseek.com/api_keys); la cuenta necesita
saldo (sin él, DeepSeek responde `402` y el chat devuelve `502 upstream`).

Para usar OpenRouter en su lugar: `LLM_PROVIDER=openrouter` y su key en `LLM_API_KEY`. Añadir
otro proveedor compatible con OpenAI es añadir un preset en `server/internal/llm/client.go`.

## Desplegar en Coolify (DigitalOcean)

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

## Desarrollo en local

```bash
npm run setup        # una vez: dependencias del widget y pregunta por el modelo (falso o API key)
npm run dev          # servidor + demo del widget (+ modelo falso si no hay LLM_API_KEY)
npm run check        # go vet, go test, formato, tipos y tests del widget
npm run check:race   # go test -race (en Windows necesita un compilador de C)
npm run seed         # datos de ejemplo (3 cursos) en server/.data; repite sin problema sobre datos de ejemplo que nadie ha tocado, y se niega si hay otros: npm run seed -- -data .data/demo
npm run export       # CSV de informes y eventos
npm run dashboard    # genera dashboard.html (necesita un modelo real)
```

En Unix, `make` a secas lista los comandos agrupados por categoría y qué hace cada uno; `make setup`, `make dev`, `make check`… son atajos a los mismos scripts de `npm`.

`npm run dev` ejecuta `server/cmd/dev`: busca puertos libres (desde 8080 y 5180), compila el servidor y
el widget, arranca todo con valores de desarrollo (`ADMIN_TOKEN=dev-token`, datos en `server/.data`) y
los para a la vez con `Ctrl+C`. Lee un `.env` opcional de la raíz (ver `.env.example`); lo que ya tengas
en el entorno del terminal tiene prioridad. El servidor sigue leyendo solo variables de entorno.

Construir la imagen como lo hace Coolify:

```bash
docker build -t feedback-chatbot .
docker run --rm -p 8080:8080 -e LLM_API_KEY=... -e ALLOWED_ORIGINS='*' feedback-chatbot
```

## Estructura del servidor

```
cmd/sirvi-feedback/   punto de entrada, conexión de piezas y apagado ordenado
cmd/dev/              arranca servidor, demo del widget y modelo falso (npm run dev)
cmd/seed/             rellena una carpeta de datos con feedback inventado de 3 cursos (npm run seed)
cmd/export/           vuelca los .jsonl a CSV sin servidor (go run ./cmd/export)
internal/feedback/    dominio: conversación, prompt, temas, eventos de uso, lectura de la respuesta del modelo, servicio y puertos
internal/llm/         adaptador LanguageModel: API compatible con OpenAI (DeepSeek, OpenRouter)
internal/storage/     adaptadores ReportStore y EventStore (ficheros JSON Lines)
internal/export/      exportación CSV de informes y eventos
internal/insights/    cifras por curso y síntesis con el modelo (dominio del dashboard)
internal/dashboard/   página HTML autocontenida del dashboard
cmd/synthesize/       genera insights.json y dashboard.html (go run ./cmd/synthesize)
internal/httpapi/     adaptador HTTP: rutas, CORS, límite de peticiones, auth de administración, ficheros del widget
internal/config/      variables de entorno
internal/devenv/      lógica de cmd/dev: .env, puertos libres, entorno del servidor
internal/fakellm/     modelo falso compatible con OpenAI, solo para desarrollo
internal/seed/        genera feedback de ejemplo reproducible (mismo -seed, mismos datos)
```
