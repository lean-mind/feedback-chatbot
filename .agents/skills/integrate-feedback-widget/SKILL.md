---
name: integrate-feedback-widget
description: Instala el widget de feedback «Sirvi» (<sirvi-feedback>) en la web de un curso que NO es este repositorio. Lee el proyecto para entender de qué curso y módulos va, rellena los parámetros, propone dónde conectar los disparadores (inicio del curso, módulo terminado, enlace «Dar feedback») y pregunta al desarrollador, con opciones múltiples, lo que no pueda decidir solo. Úsala cuando te pidan añadir, integrar o instalar el chatbot de feedback, el widget Sirvi o el feedback de alumnos en una web, plantilla, aplicación Vue, React, Next, Angular, WordPress o Moodle, aunque no digan el nombre «Sirvi».
---

# Integrar el widget de feedback en la web de un curso

Esta skill se copia al repositorio de la **web anfitriona**, en la carpeta de skills de tu agente (`.claude/skills/`, `.agents/skills/`, `.github/skills/`…). Sirve con cualquier agente de IA que lea skills; si el tuyo no las lee, pega el texto que hay al final de `docs/integracion.html`. El servidor ya está desplegado: tu trabajo es solo enganchar el widget a la web. Guía completa para humanos: `docs/integracion.html` del repositorio `lean-mind/feedback-chatbot`.

## Cómo preguntar

Lee primero, pregunta después: deduce todo lo que el proyecto permita y propón, no preguntes en abierto. Cuando tengas que preguntar:

- Usa la herramienta de preguntas con **opciones y selección múltiple** de tu entorno, si existe. Si no existe, escribe la pregunta en texto con las opciones numeradas y espera la respuesta.
- Pon primero la opción que recomiendas e indica en qué fichero y línea tendría efecto.
- Una pregunta cada vez cuando sean datos sueltos; agrupa en una sola las opciones de una misma decisión (por ejemplo, los puntos donde disparar).
- Si hay un único punto evidente, aplícalo y dilo en lugar de preguntar.

## 1. Entiende el proyecto

Mira, en este orden y sin recorrerlo entero:

- `README`, `package.json` (o `composer.json`, `pom.xml`…), `CNAME` y la config del sitio: nombre del curso, dominio, stack.
- La estructura del contenido: carpetas o rutas de módulos, lecciones, capítulos o temas, y sus títulos.
- El fichero que se carga en todas las páginas (`index.html`, layout raíz, `app.vue`, `layout.tsx`, `footer.php`…).
- Si hay noción de progreso: botón «Completar», «Siguiente lección», estado guardado, eventos de la plataforma.

## 2. Datos que necesitas

Antes de tocar ningún fichero, ten los tres. Deduce los dos últimos del proyecto y **confírmalos** con opciones (el deducido primero).

| Dato             | Regla                                             | Cómo se saca                                           | Ejemplo                         |
| ---------------- | ------------------------------------------------- | ------------------------------------------------------ | ------------------------------- |
| URL del servidor | `https` en producción, sin barra final            | No se deduce: pídela, salvo que el proyecto ya la tenga | `https://feedback.example.com`  |
| `course-id`      | `^[a-z0-9][a-z0-9-]{0,63}$`, estable para siempre | El nombre del curso en minúsculas y guiones            | `agentes-java`                  |
| Nombre del curso | texto libre, hasta 120 caracteres                 | Título del README, del sitio o de la portada           | `Desarrollo de agentes en Java` |

No inventes el `course-id`: agrupa todos los informes del curso y cambiarlo después los separa.

## 3. Disparadores: dónde preguntará Sirvi

Son los tres momentos en los que Sirvi invita al alumno a hablar. Cada invitación sale **una sola vez** por curso, módulo y navegador.

| Momento          | Cómo se activa                                        | Dónde suele encajar                                                                                                                  |
| ---------------- | ----------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ |
| Inicio del curso | Automático al cargar la etiqueta `<sirvi-feedback>`   | Nada que conectar: basta la etiqueta en el layout raíz                                                                               |
| Módulo terminado | `window.SirviFeedback?.moduleCompleted({ id, name })` | Al completar un módulo, no una página: botón «Completar», paso a la lección siguiente de **otro** módulo, página de cierre de módulo |
| Abrir a demanda  | `window.SirviFeedback.open()`                         | Un enlace «Dar feedback» en la cabecera, el pie o el menú                                                                            |

**El inicio del curso no es una opción:** queda activo siempre, porque lo da la etiqueta. Nunca ofrezcas «Solo al empezar el curso» ni ninguna opción que lo presente como alternativa a las demás: las contradice. Dilo en el enunciado de la pregunta («el inicio del curso ya queda activo; ¿qué más conecto?») y ofrece solo lo que se suma. Sale la primera vez que la web carga en un navegador, en la página por la que entre el alumno.

**«Módulo terminado» es el disparador principal**, el que da el feedback más útil. Si el curso tiene módulos (grupos, unidades, capítulos), recomiéndalo y márcalo como recomendado, aunque haya que aproximarlo: que no exista un botón «Completar» no es motivo para degradarlo ni para presentarlo como algo dudoso. El enlace «Dar feedback» es un complemento, no su sustituto.

Busca candidatos **reales** (fichero y línea) y pregunta con selección múltiple: una opción por candidato, y «Ningún disparador más» como última opción. Si hay más de 4 candidatos, agrúpalos por tipo (módulo terminado / enlace) en preguntas separadas.

## 4. Pasos

1. **Detecta el stack y la plantilla común.** La etiqueta va una sola vez, en el fichero que se carga en todas las páginas, no en cada lección: con dos etiquetas el alumno vería dos chats.
2. **Añade las dos etiquetas antes de cerrar `</body>`:**
   ```html
   <script src="https://feedback.example.com/widget/sirvi-feedback.js" defer></script>
   <sirvi-feedback
     endpoint="https://feedback.example.com/api/feedback/chat"
     course-id="agentes-java"
     course-name="Desarrollo de agentes en Java"
   ></sirvi-feedback>
   ```
   Si el proyecto tiene variables de entorno de build, guarda la URL del servidor en una (por ejemplo `FEEDBACK_SERVER_URL`) en lugar de escribirla en varios sitios.
3. **Declara el elemento si el framework lo pide.** Vue: `compilerOptions.isCustomElement: (tag) => tag === 'sirvi-feedback'`. Angular: `CUSTOM_ELEMENTS_SCHEMA` en el módulo o componente. React y Next: se usa como cualquier etiqueta; en Next carga el script con `next/script` en el layout. Si el script va en `index.html`, no hace falta nada más.
4. **Conecta los disparadores que el desarrollador eligió.** Para «módulo terminado»:
   ```js
   window.SirviFeedback?.moduleCompleted({ id: 'modelos-de-lenguaje', name: 'Modelos de lenguaje' })
   ```
   El `id` sigue la misma regla que `course-id`. Convierte el identificador interno de la web a ese formato (minúsculas, guiones) y no pases nombres con espacios o guiones bajos: el servidor responde `400`. Pásalo **una vez** por módulo terminado. Elige cómo detectar «terminado» en este orden y usa el primero que exista:
   1. Una señal explícita de la web: botón «Completar», evento de la plataforma, progreso guardado.
   2. El alumno **avanza** al siguiente módulo: compara el orden de los módulos y dispara solo si el destino es posterior. **Nunca al retroceder** ni al saltar a uno anterior.
   3. El alumno llega a la última página del módulo.

   Cubre también el **último módulo**: no hay un siguiente al que avanzar, así que dispáralo al llegar al final del curso o a su última página, o el último módulo nunca pedirá feedback. Si el alumno vuelve a un módulo ya terminado, no repitas el evento (el widget ya invita una sola vez por módulo, pero no cuentes con ello para tu lógica). Si la web no tiene noción de módulos, sáltate este paso y dilo. Para el enlace «Dar feedback», llama a `window.SirviFeedback.open()` desde su `onclick`.
5. **Content Security Policy.** Si la web define una, añade el dominio del servidor a `script-src` y a `connect-src`.
6. **Opcional:** `theme="light"` si la web tiene fondo claro.

## Reglas

- **Nunca escribas una API key** en el código ni en ficheros de la web: la tiene solo el servidor. Si ves un `sk-...` en lo que te piden, para y avisa.
- **No modifiques el widget ni copies su código** a la web: se carga siempre desde la URL del servidor.
- **No cambies nada que no sea la integración** (estilos globales, dependencias, rutas). Si algo te obliga, explica por qué antes.
- **Un solo `<sirvi-feedback>` por página**, y no dentro de un componente que se monte y desmonte.
- No toques `localStorage`: las claves `sirvi-feedback:*` son del widget.

## Verificar

Haz todo lo que puedas por tu cuenta y di claramente qué no has podido comprobar:

1. `curl -s https://feedback.example.com/healthz` devuelve `{"status":"ok"}`.
2. `curl -sI https://feedback.example.com/widget/sirvi-feedback.js` devuelve `200`.
3. Arranca la web (o su build) y comprueba que existe el elemento y que aparece la mascota; si tienes un navegador a mano, abre el chat y envía un mensaje: el `POST …/api/feedback/chat` debe responder `200`.
4. Pasa los tests, el linter y el build de la web como harías con cualquier cambio.

## Qué entregas

Un resumen corto con:

- los parámetros usados y los ficheros que has cambiado;
- los disparadores conectados, con fichero y línea;
- lo que has comprobado y su resultado, y lo que no;
- lo que le falta hacer a la persona, que casi siempre es **añadir el origen de la web a `ALLOWED_ORIGINS` en el servidor y redesplegar**. Sin eso el chat responde `403 origin-not-allowed`. El origen es esquema, dominio y puerto, sin barra final (por ejemplo `https://curso.leanmind.es`).

## Si algo falla

| Síntoma                               | Causa                                                                        | Qué hacer                                                               |
| ------------------------------------- | ---------------------------------------------------------------------------- | ----------------------------------------------------------------------- |
| No aparece la mascota                 | Script no carga, CSP o contenido mixto                                       | Pestaña Red; la web en HTTPS necesita servidor en HTTPS                 |
| `403 origin-not-allowed` o error CORS | Origen no está en `ALLOWED_ORIGINS` o difiere (`www`, `http`, puerto, barra) | Corregir en el servidor                                                 |
| `400 invalid-request`                 | `course-id` o `id` de módulo con mayúsculas, espacios o `_`                  | Normalizar el identificador                                             |
| `429 rate-limited`                    | Más de 20 mensajes por minuto desde una IP (un aula entera comparte IP)      | Subir `RATE_LIMIT_PER_MINUTE` en el servidor                            |
| `502 upstream`                        | Key del modelo inválida o sin saldo                                          | Revisar el servidor, no la web                                          |
| No vuelve a salir la invitación       | Una vez por curso, módulo y navegador                                        | Borrar las claves `sirvi-feedback:*` de `localStorage` mientras pruebas |
