# Feedback Chatbot

Chatbot de feedback para cursos online, con la mascota de Sirviendo Código. Cualquier web de un curso incrusta el Web Component `<sirvi-feedback>`; un pequeño servidor en Go guarda la API key del modelo, habla con él y almacena el feedback estructurado.

## Instalar el chatbot en un curso

Desde la raíz del repositorio **del curso**, instala la skill que lo hace por ti:

```bash
npx skills add lean-mind/feedback-chatbot --skill integrate-feedback-widget
```

Elige tu agente (Claude Code, Codex, Cursor, Copilot…) o pásalo con `-a claude-code`, `-a codex`… Con `-g` se instala para todos tus proyectos. Necesita Node 22.20 o superior.

Después abre tu agente en el repo del curso y pega este prompt, cambiando la URL por la de tu servidor:

```text
Usa la skill integrate-feedback-widget para instalar el chatbot de feedback Sirvi en este curso.

URL del servidor: https://udjgxxcoz4zmcnkif9ax1qdp.sandbox.leanmind.es

Antes de tocar nada, lee el proyecto: de qué curso va, cuáles son sus módulos y cuál es el fichero que se carga en todas las páginas. Deduce el course-id y el nombre del curso y confírmalos conmigo.

Conecta el evento de «módulo terminado» (window.SirviFeedback.moduleCompleted) para que Sirvi pida feedback cuando el alumno termina un módulo, incluido el último. El inicio del curso ya queda activo con la etiqueta. Propón también un enlace «Dar feedback» y pregúntame con opciones dónde ponerlo.

No cambies nada que no sea la integración. Al terminar, dime qué ficheros has tocado, qué has comprobado y qué me falta hacer a mí.
```

El agente lee el proyecto, rellena los parámetros, conecta los disparadores y te pregunta con opciones lo que no pueda decidir solo.

> **Falta un paso fuera de la web del curso:** añadir su origen a `ALLOWED_ORIGINS` en el servidor y redesplegar. Sin eso el chat responde `403 origin-not-allowed`.

Sin Node, o si prefieres a mano: copia [`SKILL.md`](.agents/skills/integrate-feedback-widget/SKILL.md) a la carpeta de skills de tu agente (`.claude/skills/integrate-feedback-widget/`, `.agents/skills/integrate-feedback-widget/`…). Si tu agente no lee skills, pega en él el texto del final de [`docs/integracion.html`](docs/integracion.html).

<details>
<summary>Integrarlo a mano, sin agente</summary>

```html
<script src="https://feedback.example.com/widget/sirvi-feedback.js" defer></script>
<sirvi-feedback
  endpoint="https://feedback.example.com/api/feedback/chat"
  course-id="agentes-java"
  course-name="Desarrollo de agentes en Java"
></sirvi-feedback>
```

Atributos, eventos, accesibilidad y estilos: [`docs/widget.md`](docs/widget.md). Guía completa por tecnología: [`docs/integracion.html`](docs/integracion.html).

</details>

## Generar el dashboard de feedback

Con el servidor desplegado, abre en el navegador:

**https://udjgxxcoz4zmcnkif9ax1qdp.sandbox.leanmind.es/dashboard**

Pega el `ADMIN_TOKEN` del servidor (lo tiene quien lo administra: es una variable de entorno en Coolify) y pulsa **«Generar dashboard nuevo»**. La síntesis tarda unos minutos y corre en segundo plano; la página te va diciendo cómo va y, cuando termina, muestra el dashboard. Si vuelves más tarde, entras con el token y ves el último. El token no va en la dirección y se olvida al cerrar la pestaña.

<details>
<summary>Lo mismo con <code>curl</code></summary>

```bash
curl -X POST -H "Authorization: Bearer $ADMIN_TOKEN" https://udjgxxcoz4zmcnkif9ax1qdp.sandbox.leanmind.es/api/feedback/dashboard
curl -H "Authorization: Bearer $ADMIN_TOKEN" https://udjgxxcoz4zmcnkif9ax1qdp.sandbox.leanmind.es/api/feedback/dashboard/status
curl -H "Authorization: Bearer $ADMIN_TOKEN" -o dashboard.html https://udjgxxcoz4zmcnkif9ax1qdp.sandbox.leanmind.es/api/feedback/dashboard
```

El primero lanza la generación (`202`), el segundo dice cómo va (`ready` cuando acaba) y el tercero descarga el HTML.

</details>

Si la síntesis falla, se conserva el dashboard anterior. Esa es la URL del servidor de pruebas: cámbiala por la definitiva cuando la haya. Detalles y códigos de error: [`docs/api.md`](docs/api.md).

## Desplegar el servidor

Una sola imagen (`Dockerfile`) con el servidor y el widget, lista para Coolify. Lo mínimo:

| Variable | Valor |
|----------|-------|
| `LLM_API_KEY` | La API key real del modelo ([cómo conseguirla](#usar-un-modelo-real-api-key)) |
| `ALLOWED_ORIGINS` | Los orígenes de los cursos, separados por comas y sin barra final (`*` solo para probar) |
| `ADMIN_TOKEN` | Un valor largo y aleatorio (`openssl rand -hex 32`); sin él no existen los endpoints de admin |

Más un volumen persistente en `/data` y el health check del panel desactivado. Paso a paso: [`docs/despliegue.md`](docs/despliegue.md). Todas las variables: [`docs/configuracion.md`](docs/configuracion.md).

## Desarrollo en local

**Requisitos:** [Go](https://go.dev/dl/) (la versión de `server/go.mod`) y Node 24 (`.nvmrc`). Funciona igual en macOS, Linux y Windows: no hace falta `make` ni bash.

```bash
git clone git@github.com:lean-mind/feedback-chatbot.git
cd feedback-chatbot
npm run setup   # una vez: instala el widget y pregunta si usar un modelo falso o uno real
npm run dev     # servidor + demo del widget, todo con un comando
```

Abre `http://127.0.0.1:5180` y pulsa «Terminar el módulo». **Sin `LLM_API_KEY` responde un modelo falso** con frases enlatadas: vale para probar el flujo, no para recoger feedback real. `Ctrl+C` lo para todo.

### Usar un modelo real (API key)

> Para feedback de alumnos reales, y para `npm run dashboard`, necesitas una API key real.

1. Crea la key en [platform.deepseek.com/api_keys](https://platform.deepseek.com/api_keys). La cuenta necesita saldo: sin él, DeepSeek responde `402` y el chat devuelve `502 upstream`.
2. Guárdala en `.env`, en la raíz del repo:
   - Lo más fácil: `npm run setup` y elige el modelo real; te pide la clave y la guarda.
   - A mano: copia `.env.example` a `.env` y rellena `LLM_API_KEY=...`.
3. Reinicia `npm run dev`. Ya no usa el modelo falso.

Nunca subas la key a Git (`.env` está ignorado) ni la pongas en el widget o en el build: solo la lee el servidor, en tiempo de ejecución. Para usar OpenRouter u otro modelo: [Configuración](docs/configuracion.md).

### Probar el chatbot desde otra web, en tu máquina

Levanta solo el backend con `npm run server` (o `make server`). Imprime las URLs que necesitas, por ejemplo con el puerto 8080:

- Script del widget: `http://127.0.0.1:8080/widget/sirvi-feedback.js`
- `endpoint` del chat: `http://127.0.0.1:8080/api/feedback/chat`

Usa esas URLs como «URL del servidor» al instalar el chatbot en la otra web. En este modo el servidor acepta cualquier origen (`ALLOWED_ORIGINS=*`) y solo escucha en `127.0.0.1`, así que nadie fuera de tu máquina puede llamarlo. Si prefieres limitarlo, fija `ALLOWED_ORIGINS` en el `.env`.

### Comandos

| Comando | Descripción |
|---------|-------------|
| `npm run setup` | Instala dependencias y pregunta por el modelo (falso o API key) |
| `npm run dev` | Servidor + demo del widget (+ modelo falso si no hay `LLM_API_KEY`) |
| `npm run server` | Solo el servidor y el bundle del widget, para probar desde otra web |
| `npm run check` | `go vet`, `go test`, formato, tipos y tests del widget |
| `npm run check:race` | `go test -race` (en Windows necesita un compilador de C) |
| `npm run seed` | Datos inventados de 3 cursos en `server/.data` (se niega si ya hay datos) |
| `npm run export` | Exporta informes y eventos a CSV o JSON Lines |
| `npm run dashboard` | Genera `dashboard.html` en local o publica la síntesis en Notion (necesita un modelo real) |

## Cómo encaja todo

```
página del curso ──<script>──▶ /widget/sirvi-feedback.js
     │
     ├─ <sirvi-feedback> ──POST──▶ /api/feedback/chat ──▶ API de DeepSeek
     │                                  │
     │                                  └─▶ /data/reports.jsonl ◀── GET /api/feedback/reports(.csv) (admin)
     └─ eventos de uso  ──POST──▶ /api/feedback/events ──▶ /data/events.jsonl ◀── GET /api/feedback/events(.csv) (admin)
```

El repositorio no depende de ninguna web de curso: cada curso carga el bundle con una etiqueta `<script>`. El nombre «Sirvi» (la mascota) sigue en la etiqueta `<sirvi-feedback>`, en `window.SirviFeedback` y en las variables `--sirvi-*`, que son contrato público.

### Stack tecnológico

| Capa | Tecnología |
|------|-----------|
| Servidor | Go (solo librería estándar), arquitectura hexagonal |
| Widget | Vue 3 como Web Component (`<sirvi-feedback>`), un único `sirvi-feedback.js` |
| Modelo | API compatible con OpenAI: DeepSeek (por defecto) u OpenRouter |
| Almacenamiento | JSON Lines (por defecto) o CSV; la síntesis puede publicarse en Notion |
| Despliegue | Docker, Coolify; la imagen también se publica en GHCR |
| CI | GitHub Actions |

### Estructura del proyecto

```
feedback-chatbot/
├── server/        # Módulo Go: API, prompt, adaptador del LLM y almacenes
├── widget/        # Custom element de Vue + página de demo
├── docs/          # Guías (HTML y Markdown)
├── odd/           # Especificaciones y decisiones de cada funcionalidad
├── .agents/       # Skills para agentes de IA (.claude/, .codex/ y .github/skills/ son symlinks)
├── .github/       # CI: tests, build de la imagen y publicación en GHCR
└── Dockerfile     # Una sola imagen con servidor y widget, lista para Coolify
```

## Documentación

Los `.html` son autocontenidos: ábrelos con doble clic.

### Para empezar
- [Producto y arquitectura](docs/index.html) — Diagramas y visión general
- [Integrar el chatbot en un curso](docs/integracion.html) — Paso a paso, por tecnología, con solución de problemas y un texto para un agente de IA
- [Conectar el modelo](docs/guia-conectar-modelo.html) — Cómo conseguir la API key

### Referencia
- [Widget](docs/widget.md) — Atributos, eventos, accesibilidad y estilos
- [API](docs/api.md) — Endpoints y errores
- [Configuración](docs/configuracion.md) — Variables de entorno y proveedor del modelo
- [Datos y exportación](docs/datos-y-exportacion.md) — Qué se recoge, CSV y dashboard
- [Almacenamiento y Notion](docs/almacenamiento-y-notion.md) — Adaptadores y publicar la síntesis en cada curso
- [Despliegue en Coolify](docs/despliegue.md) — Paso a paso y cosas a tener en cuenta
- [Estructura del servidor](docs/estructura-servidor.md) — Paquetes de `server/`

## Contribuir

1. Usa [Conventional Commits](https://www.conventionalcommits.org/).
2. Ejecuta `npm run check` antes de subir cambios.
3. Más detalle en [`CONTRIBUTING.md`](CONTRIBUTING.md).

Repositorio: [`lean-mind/feedback-chatbot`](https://github.com/lean-mind/feedback-chatbot).
