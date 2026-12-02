---
name: integrate-feedback-widget
description: Instala el widget de feedback «Sirvi» (<sirvi-feedback>) en la web de un curso que NO es este repositorio. Úsala cuando te pidan añadir, integrar o instalar el chatbot de feedback, el widget Sirvi o el feedback de alumnos en una web, plantilla, aplicación Vue, React, Next, Angular, WordPress o Moodle, aunque no digan el nombre «Sirvi».
---

# Integrar el widget de feedback en la web de un curso

Esta skill se copia al repositorio de la **web anfitriona** (`.claude/skills/`, `.agents/skills/`…). El servidor ya está desplegado; tu trabajo es solo enganchar el widget a la web. Guía completa para humanos: `docs/integracion.html` del repositorio `lean-mind/feedback-chatbot`.

## Datos que necesitas

Antes de tocar ningún fichero, asegúrate de tener los tres. Si falta alguno, pregúntaselo a la persona (una pregunta cada vez) y espera:

| Dato             | Regla                                             | Ejemplo                         |
| ---------------- | ------------------------------------------------- | ------------------------------- |
| URL del servidor | `https` en producción, sin barra final            | `https://feedback.example.com`  |
| `course-id`      | `^[a-z0-9][a-z0-9-]{0,63}$`, estable para siempre | `agentes-java`                  |
| Nombre del curso | texto libre, hasta 120 caracteres                 | `Desarrollo de agentes en Java` |

No inventes el `course-id`: agrupa todos los informes del curso y cambiarlo después los separa.

## Pasos

1. **Detecta el stack y la plantilla común.** Busca el fichero que se carga en todas las páginas del curso (`index.html`, layout raíz, `app.vue`, `layout.tsx`, `footer.php`…). La etiqueta va una sola vez, ahí, no en cada lección: con dos etiquetas el alumno vería dos chats.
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
4. **Conecta «módulo terminado».** Busca el punto donde el alumno termina un módulo o lección (botón «Completar», cambio de ruta, evento de la plataforma) y llama a:
   ```js
   window.SirviFeedback?.moduleCompleted({ id: 'modelos-de-lenguaje', name: 'Modelos de lenguaje' })
   ```
   El `id` sigue la misma regla que `course-id`. Convierte el identificador interno de la web a ese formato (minúsculas, guiones) y no pases nombres con espacios o guiones bajos: el servidor responde `400`. Pásalo **una vez** por módulo terminado; si el punto está en un router, comprueba que cambia de módulo y no solo de página. Si la web no tiene noción de módulos, sáltate este paso y dilo.
5. **Content Security Policy.** Si la web define una, añade el dominio del servidor a `script-src` y a `connect-src`.
6. **Opcional:** un enlace «Dar feedback» con `window.SirviFeedback.open()`, y `theme="light"` si la web es clara.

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

- los ficheros que has cambiado y el punto elegido para `moduleCompleted`;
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
