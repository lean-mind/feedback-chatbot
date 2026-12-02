---
name: widget-public-contract
description: Contrato público del widget <sirvi-feedback> que otras webs ya incrustan. Se activa al renombrar, quitar o cambiar atributos, eventos, la API window.SirviFeedback, el nombre del bundle sirvi-feedback.js, claves de localStorage, variables --sirvi-* o el cuerpo de las peticiones al servidor. Evita romper cursos que ya lo usan.
---

# Contrato público del widget

El widget se incrusta en webs de terceros que **no despliegas tú**. Todo lo de esta lista es contrato: cambiarlo rompe a quien ya lo tenga puesto, y no hay forma de avisarle. Añadir es seguro; renombrar, quitar o cambiar el significado no.

## Qué es contrato

| Superficie               | Valor actual                                                                                                                                                      | Dónde vive                                                                          |
| ------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------- |
| Etiqueta                 | `<sirvi-feedback>`                                                                                                                                                | `widget/src/public-api.ts` (`TAG_NAME`)                                             |
| Atributos                | `course-id` (obligatorio), `course-name`, `endpoint`, `theme` (`light`)                                                                                           | props en `SirviFeedback.ce.vue`; `theme` en `tokens.css` (`:host([theme='light'])`) |
| API global               | `window.SirviFeedback.moduleCompleted({ id, name? })` y `window.SirviFeedback.open()`                                                                             | `widget/src/widget-entry.ts`                                                        |
| Eventos del `window`     | `sirvi-feedback:module-completed` (detail `{ id, name? }`) y `sirvi-feedback:open`                                                                                | `public-api.ts`                                                                     |
| Bundle                   | `/widget/sirvi-feedback.js`, un solo script IIFE autocontenido                                                                                                    | `vite.config.ts`, `Dockerfile`, ruta `GET /widget/` del servidor                    |
| Variables CSS            | todas las `--sirvi-*` de `widget/src/tokens.css` (la web puede sobrescribirlas en el elemento)                                                                    | `tokens.css`, README                                                                |
| Claves de `localStorage` | `sirvi-feedback:learner-id` y `sirvi-feedback:<courseId>:asked:<momento>`                                                                                         | `feedback-triggers.ts`                                                              |
| Petición del chat        | `POST` a `endpoint` con `{ context, messages }`; el contexto lleva `moment`, `courseId`, `courseName?`, `moduleId?`, `moduleName?`, `conversationId`, `learnerId` | `feedback-client.ts`                                                                |
| Petición de eventos      | `POST` a `…/events` (el `endpoint` con `/chat` cambiado por `/events`) con `{ type, courseId, learnerId, moment, moduleId?, conversationId? }`                    | `feedback-client.ts`                                                                |
| Respuesta del chat       | `{ reply, feedback, conversationComplete }` y los códigos de error del README                                                                                     | servidor                                                                            |

El nombre «Sirvi» está en casi todo esto a propósito: el repositorio se llama Feedback Chatbot, pero **estos identificadores no se renombran**.

## Reglas

1. **Añadir, no cambiar.** Un atributo, método, evento o variable nuevos son opcionales y con valor por defecto. Una web que no los use sigue funcionando igual.
2. **No renombres ni quites** nada de la tabla. Si hace falta de verdad, mantén el nombre viejo funcionando como alias y marca el cambio como ruptura (ver abajo).
3. **Las claves de `localStorage` se conservan.** Cambiarlas hace que cada alumno vuelva a ver las invitaciones ya descartadas y que su `learnerId` cambie, y se pierde la unión de conversaciones.
4. **Registrar dos veces es inocuo.** `defineSirviFeedback` comprueba `customElements.get`; cargar el script dos veces no debe fallar. Mantenlo.
5. **El bundle sigue siendo un solo fichero** y no depende de nada de la página: sin globales nuevos aparte de `window.SirviFeedback`, y sin leer estilos de la página (Shadow DOM).
6. **Compatibilidad entre widget y servidor.** Un servidor nuevo debe aceptar el widget viejo, porque las webs cachean el script. Un campo nuevo que el servidor exija rompe a todos los incrustados: ponlo opcional o acepta su ausencia. Hoy los ids (`conversationId`, `learnerId`) ya son obligatorios; no endurezcas más.
7. **Los eventos de uso nunca bloquean al alumno.** Fallan en silencio (sin red, bloqueadores). No lances errores ni muestres mensajes por ellos.
8. **No cambies el significado** de `theme`, de `moment` (`course-start`, `module-completed`, `open-conversation`) ni de los tipos de evento (`invitation-shown`, `invitation-dismissed`, `chat-opened`): alimentan las métricas.

## Cuando el cambio es una ruptura

Si no hay más remedio que romper el contrato:

1. Pídele confirmación al responsable del repositorio antes de implementarlo.
2. Mantén el comportamiento antiguo como alias durante un periodo y avisa en el README.
3. Documenta el cambio y cómo migrar en el README y en `docs/index.html`.
4. Pon un test por cada superficie tocada que demuestre que lo antiguo sigue funcionando.

## Tests

Cada superficie de la tabla tiene (o debe tener) un test en `widget/src/*.test.ts` que la fije por la interfaz pública: renderizar la etiqueta con atributos HTML, lanzar los eventos del `window`, comprobar el cuerpo de las peticiones y las claves de `localStorage`. Si cambias algo de la tabla, el test que falla es el aviso: actualízalo solo cuando el cambio sea una ruptura aceptada.

## Antes de terminar

Desde `widget/`:

1. `npm run format:check`, `npm run typecheck` y `npm test`.
2. `npm run build` y comprueba que `dist/sirvi-feedback.js` existe y sigue siendo un único fichero.
3. Si tocaste el cuerpo de una petición, verifica que el servidor lo acepta: `cd ../server && go test -race ./...`.
4. Actualiza el README y `docs/index.html` si cambió algo de la tabla.
