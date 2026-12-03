# Datos que se recogen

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

**Exportar sin servidor.** `npm run export` (o `make export`) saca los datos del almacén configurado, sin servidor en marcha ni `ADMIN_TOKEN`. En una terminal **pregunta a dónde** exportar y **qué** exportar; con flags, o sin terminal (un script, la CI), no pregunta nada y hace lo de siempre. Los informes no se exportan a Notion: para verlos allí, publica la síntesis (ver [Notion](almacenamiento-y-notion.md#publicar-la-síntesis-en-notion)).

| A dónde (`-to`) | Qué hace                                                                                                           |
| --------------- | ------------------------------------------------------------------------------------------------------------------ |
| `csv`           | Ficheros CSV para una hoja de cálculo, en `.data/exports/` (git los ignora). Es el valor por defecto sin terminal. |
| `jsonl`         | Una copia en JSON Lines en `<out>/jsonl`. Se niega si esa carpeta ya tiene datos, para no duplicar eventos.        |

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
npm run export -- -data /ruta/a/data -out /ruta/salida
```

Cada exportación a CSV sustituye los CSV anteriores. En el servidor desplegado, lo mismo se hace con los endpoints `.csv` y el token (ver [API](api.md)). Los ficheros se crean con permisos `0640` y el módulo ignora cualquier `*.csv`, para que unas opiniones de alumnos no acaben en un commit.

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

En una terminal pregunta **dónde publicar la síntesis** (la página `dashboard.html` o Notion); con `-to`, o sin terminal (un script), no pregunta nada y escribe el `dashboard.html` de siempre. Ver [Publicar la síntesis en Notion](almacenamiento-y-notion.md#publicar-la-síntesis-en-notion).

**En el servidor desplegado** no hace falta ejecutar nada en local: `POST /api/feedback/dashboard` genera el dashboard con la key que ya tiene el servidor y `GET /api/feedback/dashboard` lo descarga (ver [API](api.md)). Solo genera `dashboard.html`; Notion sigue publicándose con `npm run dashboard -- -to notion`.

`npm run dashboard` (antes `synthesize`, que sigue valiendo) imprime la ruta del HTML y, en una terminal, lo abre en el navegador. Lee la clave del `.env` (la que guarda `npm run setup`) o de tu terminal y **se niega a
ejecutarse sin una clave real**: la prosa del dashboard la tiene que escribir un modelo de verdad, nunca el modelo
falso de desarrollo. Sin npm: `cd server && LLM_API_KEY=sk-... go run ./cmd/synthesize`.

- Los números (valoración media, temas, embudo) los calcula el código; el modelo solo redacta.
  Al modelo no le llega ningún `learnerId`.
- El ranking pone primero las medias fiables (al menos 3 valoraciones); las demás se marcan
  con «Pocas valoraciones» y van detrás.
- Usa las mismas variables `LLM_*` que el servidor. Cada ejecución sustituye los ficheros
  anteriores (permisos `0640`).
