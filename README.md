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

**Exportar sin servidor.** `npm run export` (o `make export`) saca los datos del almacén configurado, sin servidor en marcha ni `ADMIN_TOKEN`. En una terminal **pregunta a dónde** exportar y **qué** exportar; con flags, o sin terminal (un script, la CI), no pregunta nada y hace lo de siempre:

| A dónde (`-to`) | Qué hace                                                                                                              |
| --------------- | --------------------------------------------------------------------------------------------------------------------- |
| `csv`           | Ficheros CSV para una hoja de cálculo, en `.data/exports/` (git los ignora). Es el valor por defecto sin terminal.    |
| `jsonl`         | Una copia en JSON Lines en `<out>/jsonl`. Se niega si esa carpeta ya tiene datos, para no duplicar eventos.           |
| `notion`        | Sube los informes a la base de datos de Notion (solo informes). Repetirlo no duplica: cada conversación se actualiza. |

| Qué (`-what`) | Exporta                          |
| ------------- | -------------------------------- |
| `both`        | Informes y eventos (por defecto) |
| `reports`     | Solo informes                    |
| `events`      | Solo eventos                     |

```bash
npm run export                                   # pregunta a dónde y qué
npm run export -- -to csv                        # .data/exports/reports.csv y events.csv
npm run export -- -to csv -course agentes-java   # reports-agentes-java.csv y events-agentes-java.csv
npm run export -- -to jsonl -what reports        # copia JSON Lines de los informes
npm run export -- -to notion                     # sube los informes a Notion
npm run export -- -data /ruta/a/data -out /ruta/salida
```

Exportar a Notion es también la forma de **llevar los datos que ya tienes a otro almacén**: cada informe se guarda con el mismo puerto que usa el servidor. Necesita `NOTION_TOKEN` y `NOTION_REPORTS_DATABASE_ID` (en el `.env` o en el terminal; ver «Notion»), y avisa de todas las que falten. Subir muchos informes tarda: Notion admite unas 3 peticiones por segundo, y el comando muestra el progreso.

Cada exportación a CSV sustituye los CSV anteriores. En el servidor desplegado, lo mismo se hace con los endpoints `.csv` y el token (ver API). Los ficheros se crean con permisos `0640` y el módulo ignora cualquier `*.csv`, para que unas opiniones de alumnos no acaben en un commit.

**Formato del CSV.** `reports.csv` tiene una fila por elemento (formato largo: `kind`, `topic`, `text` más
los datos del informe; `course_name` y `module_name` van al final), listo para una tabla dinámica por tema. `events.csv` tiene una fila
por evento. Las celdas que empiezan por `=`, `+`, `-` o `@` llevan un `'` delante para que una
hoja de cálculo no las ejecute como fórmulas.

**Dashboard con síntesis (MVP).** Un comando lee los informes, calcula las cifras de cada curso
y pide al modelo un resumen de qué mejorar y qué funciona. Escribe `insights.json` y un
`dashboard.html` autocontenido (se abre con doble clic, sin servidor; un botón arriba cambia entre tema oscuro y claro y recuerda la elección) en `.data/exports/`:

```bash
npm run dashboard                                    # en una terminal pregunta dónde publicar
npm run dashboard -- -to dashboard                   # .data/exports/insights.json y dashboard.html
npm run dashboard -- -to notion                      # una página «Feedback» dentro de la página de cada curso
npm run dashboard -- -data /ruta/a/data -out /ruta/salida
```

En una terminal pregunta **dónde publicar la síntesis** (la página `dashboard.html` o Notion); con `-to`, o sin terminal (un script), no pregunta nada y escribe el `dashboard.html` de siempre. Ver «Publicar la síntesis en Notion».

`npm run dashboard` (antes `synthesize`, que sigue valiendo) imprime la ruta del HTML y, en una terminal, lo abre en el navegador. Lee la clave del `.env` (la que guarda `npm run setup`) o de tu terminal y **se niega a
ejecutarse sin una clave real**: la prosa del dashboard la tiene que escribir un modelo de verdad, nunca el modelo
falso de desarrollo. Sin npm: `cd server && LLM_API_KEY=sk-... go run ./cmd/synthesize`.

- Los números (valoración media, temas, embudo) los calcula el código; el modelo solo redacta.
  Al modelo no le llega ningún `learnerId`.
- El ranking pone primero las medias fiables (al menos 3 valoraciones); las demás se marcan
  con «Pocas valoraciones» y van detrás.
- Usa las mismas variables `LLM_*` que el servidor. Cada ejecución sustituye los ficheros
  anteriores (permisos `0640`).

## Dónde se guardan los datos

El dominio solo conoce dos puertos, `feedback.ReportStore` (informes) y `feedback.EventStore` (eventos de uso). Qué hay detrás se elige con variables de entorno, sin tocar código:

| Variable        | Valores                  | Por defecto | Qué guarda                                            |
| --------------- | ------------------------ | ----------- | ----------------------------------------------------- |
| `REPORTS_STORE` | `jsonl`, `csv`, `notion` | `jsonl`     | Un informe por conversación                           |
| `EVENTS_STORE`  | `jsonl`, `csv`           | `jsonl`     | Eventos de uso (invitación vista, chat abierto, etc.) |

| Adaptador | Dónde queda                                 | Para qué                                                                                                                                              |
| --------- | ------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- |
| `jsonl`   | `DATA_DIR/reports.jsonl` y `events.jsonl`   | Lo de siempre: lo más robusto, una línea mala no afecta a las demás. Es el valor por defecto.                                                         |
| `csv`     | `DATA_DIR/reports.csv` y `events.csv`       | Abrir los datos en Excel o en una herramienta de BI. Una fila legible por conversación, más una columna `data` con el informe completo; no la edites. |
| `notion`  | Una base de datos de Notion (solo informes) | Que el equipo vea y filtre el feedback en Notion. Los eventos no pueden ir a Notion (son muchos y Notion admite unas 3 peticiones por segundo).       |

Cualquier combinación vale: por ejemplo informes en Notion y eventos en `jsonl`. Los adaptadores `jsonl` y `csv` usan `DATA_DIR`, que debe poder escribirse. Quien ya tenía el servidor desplegado no cambia nada: sin estas variables sigue usando `jsonl`.

`npm run export`, `npm run dashboard` y el propio servidor leen los datos del adaptador elegido, así que cambiar `REPORTS_STORE` cambia también de dónde salen el dashboard y los CSV exportados. Los datos **no se migran** de un adaptador a otro.

### Publicar la síntesis en Notion

Es el uso recomendado de Notion: en vez de (o además de) el `dashboard.html`, el feedback ya sintetizado queda **dentro de la página de cada curso**. Lo sintetizado no lleva ningún `learnerId` ni los textos literales de los alumnos, así que sale del servidor mucho menos que un informe completo.

Para cada curso, `npm run dashboard -- -to notion` busca su página en una base de datos de Notion y mantiene dentro una subpágina **«Feedback»** que se reemplaza en cada ejecución (siempre lo último, con la misma dirección). Contiene: el titular, «Qué mejorar», «Qué funciona», los temas de los problemas, una tabla por módulo y el embudo de uso.

1. Ten (o crea) una **base de datos «Cursos»** en Notion, con una página por curso.
2. Añade a esa base de datos una columna de texto llamada exactamente `Course ID`, y rellénala con el id de cada curso, el mismo que usa el widget (`course-id`), por ejemplo `agentes-java`. También vale que la columna de título se llame `Course ID`.
3. Crea una integración en [notion.so/profile/integrations](https://www.notion.so/profile/integrations) y añádela como conexión a la base de datos (menú `···` → _Connections_); así podrá escribir en la base y en las páginas que contiene.
4. Pon en el `.env` (o en el terminal): `NOTION_TOKEN` y `NOTION_COURSES_DATABASE_ID` (los 32 caracteres hexadecimales de la URL de la base de datos; vale con o sin guiones).
5. Ejecuta `npm run dashboard -- -to notion`.

Lo que conviene saber:

- **No crea páginas de curso.** Si un curso no tiene página (o su `Course ID` no coincide), lo dice y sigue con los demás. Si hay varias páginas con el mismo `Course ID`, usa la primera y lo avisa.
- **Comprueba antes de gastar.** Lee la base de datos y valida la configuración **antes** de preguntar nada al modelo; una configuración mal puesta no cuesta dinero.
- **Nunca deja una página vacía.** Escribe el contenido nuevo primero y borra el viejo después: si falla a medias, se queda lo anterior. Un fallo de un curso no detiene a los demás.
- Sigue exigiendo una API key real del modelo, y si ningún curso se pudo sintetizar no publica nada, como con el dashboard.
- Al reemplazar el contenido, los bloques anteriores van a la papelera de Notion, de donde se pueden recuperar.
- Está probado contra un doble de la API de Notion que impone los límites reales, no contra un espacio de trabajo real. Usa `Notion-Version: 2022-06-28`.

### Notion como almacén de informes (opcional)

Opción distinta de la anterior: guardar **cada informe completo** en Notion (`REPORTS_STORE=notion`). El texto de los alumnos y su `learnerId` salen de tu servidor, así que para ver el feedback en Notion se recomienda publicar la síntesis (arriba). Se mantiene para quien quiera los informes crudos allí.

1. Crea una integración en [notion.so/profile/integrations](https://www.notion.so/profile/integrations) y copia su token (`NOTION_TOKEN`). Una integración **solo para esto**, con acceso solo a esa base de datos.
2. Crea una base de datos (tabla) con estas columnas, con **estos nombres y tipos exactos**. La columna de título (`Name`, por defecto) puede llamarse como quieras: guarda el id de la conversación.

   | Columna                                                                | Tipo   |
   | ---------------------------------------------------------------------- | ------ |
   | `Course ID`, `Course`, `Module`, `Summary`, `Data`                     | Text   |
   | `Expectations`, `Concerns`, `Highlights`, `Pain points`, `Suggestions` | Text   |
   | `Moment`, `Experience level`, `Sentiment`                              | Select |
   | `Satisfaction`                                                         | Number |
   | `Received at`                                                          | Date   |

3. En la base de datos, añade tu integración como conexión (menú `···` → _Connections_).
4. Copia el id de la base de datos: los 32 caracteres hexadecimales de su URL (`NOTION_REPORTS_DATABASE_ID`; vale con o sin guiones).
5. Arranca con `REPORTS_STORE=notion`, `NOTION_TOKEN=…` y `NOTION_REPORTS_DATABASE_ID=…`.

Al arrancar, el servidor lee la base de datos y **no arranca** si falta una columna o tiene otro tipo: lista todas las que fallan. La columna `Data` guarda el informe completo en JSON (la lectura se fía de ella, no de las columnas legibles): no la borres ni la edites.

Lo que conviene saber:

- **Privacidad:** el texto de los alumnos y su `learnerId` salen de tu servidor hacia Notion, un tercero. Revisa el contrato de tratamiento de datos de tu organización antes de activarlo.
- **Latencia y fallos:** guardar el informe se hace dentro de la petición del chat. Con Notion tarda más (unos cientos de milisegundos) y Notion limita las peticiones. El adaptador reintenta con espera cuando Notion responde 429 o 5xx, hasta 4 veces; si aun así falla, el guardado falla como con cualquier otro almacén.
- **Versión de la API:** usa `Notion-Version: 2022-06-28`. Notion ha publicado `2025-09-03` (bases de datos y _data sources_ separadas) y marca como obsoletos los endpoints por `database_id` en esa versión, pero los mantiene documentados para `2022-06-28`.
- `NOTION_API_URL` (opcional) cambia la dirección de la API; debe ser `https://` (o `http://127.0.0.1` / `http://localhost` para pruebas). El token se envía a esa dirección.
- Este adaptador está probado contra un doble de la API de Notion que impone los límites reales (2000 caracteres por texto, 100 elementos por lista, tipos por columna), no contra un espacio de trabajo real.

### Añadir otro adaptador

1. Implementa `feedback.ReportStore` (y, si procede, `feedback.EventStore`) en `internal/storage/<nombre>`; no importes otros adaptadores.
2. Haz que su test llame a `storagetest.RunReportStore` / `storagetest.RunEventStore`: es el contrato que cualquier adaptador debe pasar (un informe guardado otra vez sustituye al anterior y conserva su posición, filtro por curso, lista vacía no nula, todos los campos intactos, concurrencia).
3. Añade el nombre en `internal/config` (`reportStores` / `eventStores`) y su `case` en `internal/composition`.

## Configuración

| Variable                      | Por defecto                                                | Descripción                                                                                                                                                |
| ----------------------------- | ---------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `LLM_API_KEY`                 | — (obligatoria)                                            | API key del proveedor. Solo en tiempo de ejecución: nunca la expongas en el build.                                                                         |
| `ALLOWED_ORIGINS`             | — (obligatoria)                                            | Orígenes de los cursos separados por comas, p. ej. `https://curso.leanmind.es,https://labs.leanmind.es`. `*` permite cualquier web.                        |
| `LLM_PROVIDER`                | `deepseek`                                                 | `deepseek` (API de DeepSeek) u `openrouter`.                                                                                                               |
| `LLM_MODEL`                   | `deepseek-flash` (`deepseek/deepseek-chat` con OpenRouter) | Modelo del proveedor. Debe admitir salida JSON (`response_format`).                                                                                        |
| `LLM_BASE_URL`                | la del proveedor                                           | Solo para apuntar a otra URL compatible con OpenAI (un proxy, otra región…).                                                                               |
| `ADMIN_TOKEN`                 | vacío                                                      | Activa el endpoint de informes. Usa un valor largo y aleatorio (`openssl rand -hex 32`).                                                                   |
| `EVENT_RATE_LIMIT_PER_MINUTE` | `60`                                                       | Eventos de uso por IP y minuto, aparte del límite del chat. `0` lo desactiva.                                                                              |
| `RATE_LIMIT_PER_MINUTE`       | `20`                                                       | Peticiones de chat por IP y minuto. `0` lo desactiva.                                                                                                      |
| `TRUST_PROXY`                 | `false` (`true` en la imagen)                              | Toma la IP del cliente de la última entrada de `X-Forwarded-For`. Solo detrás de un proxy inverso.                                                         |
| `DATA_DIR`                    | `/data`                                                    | Dónde escriben sus ficheros los adaptadores `jsonl` y `csv`. Monta aquí un volumen persistente. Si no se puede escribir, el servidor no arranca y lo dice. |
| `REPORTS_STORE`               | `jsonl`                                                    | Adaptador de los informes: `jsonl`, `csv` o `notion`. Ver «Dónde se guardan los datos».                                                                    |
| `EVENTS_STORE`                | `jsonl`                                                    | Adaptador de los eventos de uso: `jsonl` o `csv`.                                                                                                          |
| `NOTION_TOKEN`                | —                                                          | Obligatoria con `REPORTS_STORE=notion`. Token de la integración. Solo en tiempo de ejecución: nunca en el código ni en los logs.                           |
| `NOTION_REPORTS_DATABASE_ID`  | —                                                          | Obligatoria con `REPORTS_STORE=notion`. Los 32 caracteres hexadecimales del id de la base de datos.                                                        |
| `NOTION_COURSES_DATABASE_ID`  | —                                                          | Obligatoria con `npm run dashboard -- -to notion`. Los 32 caracteres hexadecimales del id de la base de datos de cursos, con la columna `Course ID`.       |
| `NOTION_API_URL`              | `https://api.notion.com`                                   | Solo para pruebas o un proxy. Debe ser `https://` (o `http://127.0.0.1`).                                                                                  |
| `WIDGET_DIR`                  | vacío (`/widget` en la imagen)                             | Sirve el bundle del widget bajo `/widget/`.                                                                                                                |
| `PORT`                        | `8080`                                                     | Puerto de escucha.                                                                                                                                         |
| `HOST`                        | vacío (todas)                                              | Dirección de escucha. `npm run dev` la fija a `127.0.0.1`; en producción déjala vacía.                                                                     |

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
npm run export       # pregunta a dónde (CSV, copia JSON Lines o Notion) y qué exportar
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
cmd/export/           saca los datos a CSV, a una copia JSON Lines o a Notion, sin servidor (npm run export)
internal/cli/         preguntas y detección de terminal de las herramientas de línea de comandos
internal/feedback/    dominio: conversación, prompt, temas, eventos de uso, lectura de la respuesta del modelo, servicio y puertos
internal/llm/         adaptador LanguageModel: API compatible con OpenAI (DeepSeek, OpenRouter)
internal/storage/     adaptador JSON Lines de ReportStore y EventStore (el de por defecto)
internal/storage/csvfile/   adaptador CSV legible en hojas de cálculo
internal/storage/notion/    adaptadores de Notion con net/http: almacén de informes y publicador de la síntesis en cada curso
internal/storage/storagetest/ el contrato que todo adaptador de almacén debe pasar
internal/composition/ elige y construye los adaptadores según la configuración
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
