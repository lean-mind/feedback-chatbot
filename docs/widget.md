# Incrustar el widget en cualquier curso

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
