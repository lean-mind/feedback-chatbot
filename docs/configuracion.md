# Configuración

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
| `REPORTS_STORE`               | `jsonl`                                                    | Adaptador de los informes: `jsonl` o `csv`. Ver [Almacenamiento](almacenamiento-y-notion.md).                                                                              |
| `EVENTS_STORE`                | `jsonl`                                                    | Adaptador de los eventos de uso: `jsonl` o `csv`.                                                                                                          |
| `NOTION_TOKEN`                | —                                                          | Obligatoria con `npm run dashboard -- -to notion`. Token de la integración. Solo en tiempo de ejecución: nunca en el código ni en los logs.                |
| `NOTION_COURSES_DATABASE_ID`  | —                                                          | Obligatoria con `npm run dashboard -- -to notion`. Los 32 caracteres hexadecimales del id de la base de datos de cursos, con la columna `Course ID`.       |
| `NOTION_API_URL`              | `https://api.notion.com`                                   | Solo para pruebas o un proxy. Debe ser `https://` (o `http://127.0.0.1`).                                                                                  |
| `WIDGET_DIR`                  | vacío (`/widget` en la imagen)                             | Sirve el bundle del widget bajo `/widget/`.                                                                                                                |
| `PORT`                        | `8080`                                                     | Puerto de escucha.                                                                                                                                         |
| `HOST`                        | vacío (todas)                                              | Dirección de escucha. `npm run dev` la fija a `127.0.0.1`; en producción déjala vacía.                                                                     |

## Proveedor del modelo

Por defecto el servidor llama directamente a la API de DeepSeek
(`https://api.deepseek.com/chat/completions`) con `deepseek-flash`. Envía
`thinking: {"type": "disabled"}`, porque el modo de razonamiento viene activado por defecto y
en turnos tan cortos solo añade latencia y coste. La key se crea en
[platform.deepseek.com/api_keys](https://platform.deepseek.com/api_keys); la cuenta necesita
saldo (sin él, DeepSeek responde `402` y el chat devuelve `502 upstream`).

Para usar OpenRouter en su lugar: `LLM_PROVIDER=openrouter` y su key en `LLM_API_KEY`. Añadir
otro proveedor compatible con OpenAI es añadir un preset en `server/internal/llm/client.go`.
