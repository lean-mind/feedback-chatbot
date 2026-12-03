# Dónde se guardan los datos

El dominio solo conoce dos puertos, `feedback.ReportStore` (informes) y `feedback.EventStore` (eventos de uso). Qué hay detrás se elige con variables de entorno, sin tocar código:

| Variable        | Valores        | Por defecto | Qué guarda                                            |
| --------------- | -------------- | ----------- | ----------------------------------------------------- |
| `REPORTS_STORE` | `jsonl`, `csv` | `jsonl`     | Un informe por conversación                           |
| `EVENTS_STORE`  | `jsonl`, `csv` | `jsonl`     | Eventos de uso (invitación vista, chat abierto, etc.) |

| Adaptador | Dónde queda                               | Para qué                                                                                                                                              |
| --------- | ----------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- |
| `jsonl`   | `DATA_DIR/reports.jsonl` y `events.jsonl` | Lo de siempre: lo más robusto, una línea mala no afecta a las demás. Es el valor por defecto.                                                         |
| `csv`     | `DATA_DIR/reports.csv` y `events.csv`     | Abrir los datos en Excel o en una herramienta de BI. Una fila legible por conversación, más una columna `data` con el informe completo; no la edites. |

Cualquier combinación vale: por ejemplo informes en `csv` y eventos en `jsonl`. Los adaptadores `jsonl` y `csv` usan `DATA_DIR`, que debe poder escribirse. Quien ya tenía el servidor desplegado no cambia nada: sin estas variables sigue usando `jsonl`.

`npm run export`, `npm run dashboard` y el propio servidor leen los datos del adaptador elegido, así que cambiar `REPORTS_STORE` cambia también de dónde salen el dashboard y los CSV exportados. Los datos **no se migran** de un adaptador a otro.

## Publicar la síntesis en Notion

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

## Añadir otro adaptador

1. Implementa `feedback.ReportStore` (y, si procede, `feedback.EventStore`) en `internal/storage/<nombre>`; no importes otros adaptadores.
2. Haz que su test llame a `storagetest.RunReportStore` / `storagetest.RunEventStore`: es el contrato que cualquier adaptador debe pasar (un informe guardado otra vez sustituye al anterior y conserva su posición, filtro por curso, lista vacía no nula, todos los campos intactos, concurrencia).
3. Añade el nombre en `internal/config` (`reportStores` / `eventStores`) y su `case` en `internal/composition`.
