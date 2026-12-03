# Feedback Chatbot

Chatbot de feedback para cursos online, con la mascota de Sirviendo Código. Cualquier web de un curso incrusta el Web Component `<sirvi-feedback>`; un pequeño servidor en Go guarda la API key del modelo, habla con él y almacena el feedback estructurado.

## Stack tecnológico

| Capa | Tecnología |
|------|-----------|
| Servidor | Go (solo librería estándar), arquitectura hexagonal |
| Widget | Vue 3 como Web Component (`<sirvi-feedback>`), un único `sirvi-feedback.js` |
| Modelo | API compatible con OpenAI: DeepSeek (por defecto) u OpenRouter |
| Almacenamiento | JSON Lines (por defecto) o CSV; la síntesis puede publicarse en Notion |
| Despliegue | Docker, Coolify (DigitalOcean) |
| CI | GitHub Actions |

## Inicio rápido

**Requisitos:** [Go](https://go.dev/dl/) (la versión de `server/go.mod`) y Node 24 (`.nvmrc`). Funciona igual en macOS, Linux y Windows: no hace falta `make` ni bash.

```bash
git clone git@github.com:lean-mind/feedback-chatbot.git
cd feedback-chatbot
npm run setup   # una vez: instala el widget y pregunta si usar un modelo falso o uno real
npm run dev     # servidor + demo del widget, todo con un comando
```

Abre `http://127.0.0.1:5180` y pulsa «Terminar el módulo». **Sin `LLM_API_KEY` responde un modelo falso** con frases enlatadas: vale para probar el flujo, no para recoger feedback real. Para eso, [consigue una API key](#usar-un-modelo-real-api-key). `Ctrl+C` lo para todo.

## Usar un modelo real (API key)

> El modelo falso solo sirve para probar el flujo. **Para feedback de alumnos reales, y para `npm run dashboard`, necesitas una API key real.**

1. Crea la key en [platform.deepseek.com/api_keys](https://platform.deepseek.com/api_keys). La cuenta necesita saldo: sin él, DeepSeek responde `402` y el chat devuelve `502 upstream`.
2. Guárdala en `.env`, en la raíz del repo:
   - Lo más fácil: `npm run setup` y elige el modelo real; te pide la clave y la guarda.
   - A mano: copia `.env.example` a `.env` y rellena `LLM_API_KEY=...`.
3. Reinicia `npm run dev`. Ya no usa el modelo falso.

Nunca subas la key a Git (`.env` está ignorado) ni la pongas en el widget o en el build: solo la lee el servidor, en tiempo de ejecución. En producción va como variable de entorno (ver [Despliegue](docs/despliegue.md)). Para usar OpenRouter u otro modelo: [Configuración](docs/configuracion.md).

## Comandos

| Comando | Descripción |
|---------|-------------|
| `npm run setup` | Instala dependencias y pregunta por el modelo (falso o API key) |
| `npm run dev` | Servidor + demo del widget (+ modelo falso si no hay `LLM_API_KEY`) |
| `npm run server` | Solo el servidor y el bundle del widget, para probar el chatbot desde otra web en tu máquina (ver abajo) |
| `npm run check` | `go vet`, `go test`, formato, tipos y tests del widget |
| `npm run check:race` | `go test -race` (en Windows necesita un compilador de C) |
| `npm run seed` | Datos inventados de 3 cursos en `server/.data` (se niega si ya hay datos) |
| `npm run export` | Exporta informes y eventos a CSV o JSON Lines |
| `npm run dashboard` | Genera `dashboard.html` o publica la síntesis en Notion (necesita un modelo real) |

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

## Integrar el widget en un curso

### Recomendado: que te ayude un agente de IA

Funciona con cualquier agente que lea skills (Claude Code, Codex, Copilot, Cursor…). La skill lee el repositorio del curso, rellena los parámetros y propone dónde conectar los disparadores de Sirvi (inicio del curso, módulo terminado, enlace «Dar feedback»), preguntándote con opciones lo que no pueda decidir solo.

1. Desde la raíz del repositorio **del curso**, instálala con un comando:

   ```bash
   npx skills add lean-mind/feedback-chatbot --skill integrate-feedback-widget
   ```

   Elige tu agente (o pásalo con `-a claude-code`, `-a codex`, `-a cursor`, `-a github-copilot`…) y la deja en la carpeta de skills que ese agente lee. Con `-g` se instala para todos tus proyectos. Necesita Node 22.20 o superior.

   Sin Node, o si prefieres a mano: copia [`.agents/skills/integrate-feedback-widget/SKILL.md`](.agents/skills/integrate-feedback-widget/SKILL.md) a la carpeta de skills de tu agente en el repo del curso (`.claude/skills/integrate-feedback-widget/`, `.agents/skills/integrate-feedback-widget/`…).
2. Ten a mano la **URL del servidor** donde está desplegado el chatbot.
3. Abre tu agente en el repo del curso y pídele, por ejemplo: «Instala el chatbot de feedback en este curso».

Si tu agente no lee skills, pega en él el texto del final de [`docs/integracion.html`](docs/integracion.html). Al terminar te dirá qué cambió y qué comprobó. Falta un paso fuera de la web: añadir su origen a `ALLOWED_ORIGINS` en el servidor y redesplegar, o el chat responde `403 origin-not-allowed`.

### Probarlo en la web de un curso, en local

Levanta solo el backend con `npm run server` (o `make server`). Imprime las URLs que necesitas, por ejemplo con el puerto 8080:

- Script del widget: `http://127.0.0.1:8080/widget/sirvi-feedback.js`
- `endpoint` del chat: `http://127.0.0.1:8080/api/feedback/chat`

Usa esas URLs como «URL del servidor» al instalar el chatbot en la otra web. En este modo el servidor acepta cualquier origen (`ALLOWED_ORIGINS=*`) y solo escucha en `127.0.0.1`, así que nadie fuera de tu máquina puede llamarlo. Si prefieres limitarlo, fija `ALLOWED_ORIGINS` en el `.env`. Sin `LLM_API_KEY` responde el modelo falso.

### A mano

```html
<script src="https://feedback.example.com/widget/sirvi-feedback.js" defer></script>
<sirvi-feedback
  endpoint="https://feedback.example.com/api/feedback/chat"
  course-id="agentes-java"
  course-name="Desarrollo de agentes en Java"
></sirvi-feedback>
```

El origen de la página tiene que estar en `ALLOWED_ORIGINS`. Atributos, eventos, accesibilidad y estilos: [`docs/widget.md`](docs/widget.md).

## Estructura del proyecto

```
feedback-chatbot/
├── server/        # Módulo Go: API, prompt, adaptador del LLM y almacenes
├── widget/        # Custom element de Vue + página de demo
├── docs/          # Guías (HTML y Markdown)
├── odd/           # Especificaciones y decisiones de cada funcionalidad
├── .agents/       # Skills para agentes de IA (.claude/, .codex/ y .github/skills/ son symlinks)
├── .github/       # CI: tests del servidor, comprobaciones del widget y build de la imagen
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

1. Crea una rama desde `main` y usa [Conventional Commits](https://www.conventionalcommits.org/).
2. Ejecuta `npm run check` antes de subir cambios.
3. Más detalle en [`CONTRIBUTING.md`](CONTRIBUTING.md).

Repositorio: [`lean-mind/feedback-chatbot`](https://github.com/lean-mind/feedback-chatbot).
