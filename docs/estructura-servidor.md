# Estructura del servidor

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
internal/notion/    publicador de la síntesis en Notion (net/http): una subpágina «Feedback» en la página de cada curso
internal/storage/storagetest/ el contrato que todo adaptador de almacén debe pasar
internal/composition/ elige y construye los adaptadores según la configuración
internal/export/      exportación CSV de informes y eventos
internal/insights/    cifras por curso y síntesis con el modelo (dominio del dashboard)
internal/dashboard/   página HTML autocontenida del dashboard
internal/dashboardjob/ refresca el dashboard en segundo plano a petición del administrador (POST /api/feedback/dashboard)
cmd/synthesize/       genera insights.json y dashboard.html (go run ./cmd/synthesize)
internal/httpapi/     adaptador HTTP: rutas, CORS, límite de peticiones, auth de administración, ficheros del widget
internal/config/      variables de entorno
internal/devenv/      lógica de cmd/dev: .env, puertos libres, entorno del servidor
internal/fakellm/     modelo falso compatible con OpenAI, solo para desarrollo
internal/seed/        genera feedback de ejemplo reproducible (mismo -seed, mismos datos)
```
