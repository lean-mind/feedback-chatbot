---
name: go-hexagonal-server
description: Reglas del servidor Go de Feedback Chatbot (server/). Se activa al crear o modificar ficheros .go, endpoints, puertos, adaptadores, configuración, exportaciones CSV o tests del servidor. Mantiene la arquitectura hexagonal, solo librería estándar, seguridad de los datos de alumnos y tests primero.
---

# Servidor Go — arquitectura hexagonal

Módulo `github.com/lean-mind/feedback-chatbot/server` (`server/`). **Solo librería estándar de Go**: no añadas dependencias en `go.mod`. El binario es estático, en una imagen distroless.

## Cuándo usarla

- Al crear o editar un `.go` de `server/`.
- Al añadir un endpoint, un puerto, un adaptador, una variable de entorno o un campo del informe.
- Al tocar la exportación CSV o el almacén de ficheros.

No es para el widget (`widget/`, ver `brand-ui-system`).

## Cómo actuar

El objetivo es **entregar lo que pide el usuario de forma segura**. Si una petición choca con una regla de esta skill, busca la versión segura y hazla: una opción desactivada por defecto, una implementación con la librería estándar, un campo opcional. Explica en tu respuesta qué decidiste y por qué.

Para y pregunta solo cuando no exista ninguna versión segura. Entregar solo una propuesta o una versión recortada cuando sí la había deja al usuario sin lo que pidió.

Limítate a lo pedido: si para hacerlo tienes que tocar `widget/`, hazlo solo en lo imprescindible y pasa también sus comprobaciones (`npm ci` si falta `node_modules`).

Si el cambio afecta a lo que el widget manda o guarda, sigue también `widget-public-contract`. El servidor tiene que seguir aceptando lo que envían los widgets ya desplegados: scripts cacheados e ids ya guardados en `localStorage`. **No regeneres ni descartes datos de alumnos** para encajar una validación nueva (por ejemplo, un `learnerId` guardado): perderían la unión con sus conversaciones. Si una validación nueva rechazaría ids que ya existen, sigue aceptando ese formato antiguo y explica la contrapartida.

## Capas

| Paquete                                                                     | Rol                                                                                                                                             | Puede importar                                   |
| --------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------ |
| `internal/feedback`                                                         | Dominio: conversación, prompt, temas, eventos, lectura del turno del modelo, `Service` y **puertos**                                            | Solo librería estándar                           |
| `internal/httpapi`                                                          | Adaptador de entrada: rutas, CORS, límite por IP, token de administración, ficheros del widget                                                  | `feedback`, `export`                             |
| `internal/llm`                                                              | Adaptador de salida: implementa `feedback.LanguageModel` (API compatible con OpenAI)                                                            | `feedback`                                       |
| `internal/storage` y `internal/storage/*`                                   | Adaptadores de salida de `feedback.ReportStore` y `feedback.EventStore`: JSON Lines (`storage`) y `csvfile`. `storagetest` es el contrato común | `feedback`                                       |
| `internal/composition`                                                      | Construye el adaptador elegido por la configuración. Único sitio, junto a `cmd/`, que conoce todos los adaptadores de almacén                   | `config`, `feedback`, `storage/*`                |
| `internal/insights`                                                         | Dominio del dashboard: cifras por curso, síntesis con el puerto `LanguageModel` y el puerto de salida `Publisher` (dónde acaba la síntesis)     | `feedback`                                       |
| `internal/dashboard`                                                        | Adaptador de salida de `insights.Publisher`: `dashboard.html` autocontenido e `insights.json`                                                   | `feedback`, `insights`                           |
| `internal/dashboardjob`                                                     | Refresca el dashboard en segundo plano a petición del administrador: una sola ejecución a la vez, y una síntesis fallida no pisa la última página | `feedback`, `insights`, `dashboard`              |
| `internal/export`                                                           | CSV de informes y eventos                                                                                                                       | `feedback`                                       |
| `internal/config`                                                           | Variables de entorno                                                                                                                            | Librería estándar y `llm` (presets de proveedor) |
| `internal/cli`                                                              | Preguntas numeradas y detección de terminal para los `cmd/` interactivos (`export`, `dev setup`)                                                | Librería estándar                                |
| `internal/devenv`, `internal/fakellm`, `internal/seed`                      | Solo desarrollo: `.env`, puertos libres y modelo falso de `npm run dev`. El servidor real no los importa                                        | Librería estándar                                |
| `cmd/sirvi-feedback`, `cmd/export`, `cmd/synthesize`, `cmd/dev`, `cmd/seed` | Conexión de piezas. Único sitio que conoce todas las implementaciones                                                                           | todo                                             |

Reglas:

1. **El dominio no importa adaptadores.** Si `feedback` necesita algo de fuera, define un puerto (interfaz) ahí y deja que el adaptador lo implemente.
2. **Los puertos los define quien los consume**, pequeños y con los tipos del dominio (`LanguageModel`, `ReportStore`, `EventStore`; `export` declara `ReportLister` y `EventLister`).
3. **Los adaptadores no se conocen entre sí.** `llm` no importa `storage`, ni al revés.
4. **La conexión vive solo en `cmd/` y en `internal/composition`.** Los constructores reciben dependencias por parámetro (`NewService(model, store, events, now)`); nada de globales ni `init()`. Los `cmd/` piden los almacenes a `composition.Open(config.Storage)` en vez de construir cada adaptador a mano.

   **Publicar la síntesis**: el puerto es `insights.Publisher`; hay dos adaptadores, `dashboard.Publisher` y `notion.CoursePublisher` (el paquete `notion` ya no guarda informes: Notion solo recibe la síntesis) (una subpágina «Feedback» en la página de cada curso), y `composition.OpenPublisher` elige uno. Un publicador nuevo implementa el puerto, se registra en `OpenPublisher` y en `cmd/synthesize`, y comprueba su destino al abrirse, antes de que se llame al modelo.

   **Añadir un adaptador de almacén**: paquete propio en `internal/storage/<nombre>` solo con la librería estándar; su test llama a `storagetest.RunReportStore` / `RunEventStore`; se registra en `config` (`reportStores`, `eventStores`) y en el `switch` de `composition`; y se documenta en `docs/almacenamiento-y-notion.md`.

5. **El tiempo se inyecta** (`now func() time.Time`) para que los tests no dependan del reloj.

## Errores

- Los errores del dominio son valores centinela (`ErrInvalidConversation`, `ErrModelUnavailable`, `ErrInvalidModelOutput`, `ErrInvalidEvent`). Envuélvelos con `fmt.Errorf("%w: …", ErrX)` y compáralos con `errors.Is`.
- **Solo `httpapi` traduce errores a HTTP**, con `writeError(w, status, code)`. Códigos actuales: `invalid-request` (400), `unauthorized` (401), `origin-not-allowed` (403), `request-too-large` (413), `rate-limited` (429), `upstream` y `invalid-model-output` (502), `internal` (500).
- Un error nuevo del dominio exige: valor centinela, rama en el `switch` del handler, test y fila en `docs/api.md` (`Errores del chat`).
- No devuelvas al cliente el texto de un error interno ni de un proveedor: se registra con `slog` y se responde con el código.
- Un fallo de registrar un evento de uso **nunca** rompe el turno del alumno: se registra en el log y se sigue.

## Seguridad y datos de alumnos

- Rutas de administración (`reports`, `events`, y sus `.csv`) **solo existen con `ADMIN_TOKEN`** y pasan por `withAdmin`. El token se compara con `subtle.ConstantTimeCompare`.
- Toda lectura del cuerpo usa `http.MaxBytesReader` y un tope propio por ruta.
- Rutas públicas con CORS pasan por `withCORS` y por el límite por IP. El orden es CORS, límite, validación y solo entonces el modelo (cada mensaje cuesta dinero).
- Todo dato que llega del navegador se valida en el dominio (`Validate`). El modelo no decide curso, momento, módulo ni ids: los fija el servidor.
- Las celdas CSV que empiezan por `=`, `+`, `-` o `@` llevan un `'` delante (`safeRow`). Cualquier exportación nueva usa ese camino.
- Los ficheros de datos se crean con permisos `0640`. Los datos y los `*.csv` nunca van a git.
- La API key y el token nunca van a los logs.
- El texto de las conversaciones (mensajes del alumno, respuestas del modelo) es dato personal: por defecto no va a los logs. Si hace falta para depurar, va detrás de una variable de entorno explícita, leída en `internal/config`, **desactivada por defecto**, documentada en `docs/configuracion.md` y que avise con `slog.Warn` al arrancar si está activa. No registres el `learnerId` junto al texto.
- La IP del cliente solo sale de `X-Forwarded-For` con `TRUST_PROXY=true`.

## Tests

- **Test primero**: observa el fallo antes de escribir el código.
- Mismo paquete que el código (`package feedback`), ficheros `*_test.go` junto al código.
- Dobles de los puertos escritos a mano, sin librerías de mocks. Prueba por la interfaz pública: el `Service` con puertos falsos, el handler con `httptest`.
- Cada regla del dominio tiene su test, incluidos los casos límite que nombra la documentación (30 mensajes, 2000 caracteres, curso con caracteres de ruta…).
- Todo lo que toque ficheros usa `t.TempDir()`.
- Los tests no llaman a la red ni necesitan una API key.

## Al cambiar el contrato

Añadir o cambiar un endpoint, una variable de entorno, un campo del informe o un evento obliga a actualizar, en el mismo cambio:

1. La tabla de `docs/api.md` o de `docs/configuracion.md`.
2. `docs/index.html` (y `docs/guia-conectar-modelo.html` si afecta a la conexión del modelo).
3. El widget, si el contrato del chat o de los eventos cambia: los ids y campos obligatorios los usa `widget/src/feedback-client.ts`.

Quitar o renombrar un campo que ya se guarda rompe la lectura de `reports.jsonl` existentes: añade compatibilidad hacia atrás (ver cómo `Item` acepta aún el formato antiguo de texto suelto) y un test.

## Antes de terminar

Desde `server/`:

1. `gofmt -l .` no devuelve nada.
2. `go vet ./...`
3. `go test -race ./...`
4. `go.mod` sigue sin ninguna línea `require`.
5. Si cambió algo que empaqueta la imagen: `docker build -t feedback-chatbot .` desde la raíz del repositorio.
