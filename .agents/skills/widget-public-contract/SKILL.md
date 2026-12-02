---
name: widget-public-contract
description: Contrato público del widget <sirvi-feedback> que otras webs ya incrustan. Se activa al renombrar, quitar o cambiar atributos, eventos, la API window.SirviFeedback, el nombre del bundle sirvi-feedback.js, claves de localStorage, variables --sirvi-* o el cuerpo de las peticiones al servidor. Evita romper cursos que ya lo usan.
---

# Contrato público del widget

El widget se incrusta en webs de terceros que **no despliegas tú**. Todo lo de esta lista es contrato: cambiarlo rompe a quien ya lo tenga puesto, y no hay forma de avisarle. Añadir es seguro; renombrar, quitar o cambiar el significado no.

## Qué es contrato

| Superficie               | Valor actual                                                                                                                                                                          | Dónde vive                                                                          |
| ------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------- |
| Etiqueta                 | `<sirvi-feedback>`                                                                                                                                                                    | `widget/src/public-api.ts` (`TAG_NAME`)                                             |
| Atributos                | `course-id` (obligatorio), `course-name`, `endpoint`, `theme` (`light`)                                                                                                               | props en `SirviFeedback.ce.vue`; `theme` en `tokens.css` (`:host([theme='light'])`) |
| API global               | `window.SirviFeedback.moduleCompleted({ id, name? })` y `window.SirviFeedback.open()`                                                                                                 | `widget/src/widget-entry.ts`                                                        |
| Eventos del `window`     | `sirvi-feedback:module-completed` (detail `{ id, name? }`) y `sirvi-feedback:open`                                                                                                    | `public-api.ts`                                                                     |
| Bundle                   | `/widget/sirvi-feedback.js`, un solo script IIFE autocontenido                                                                                                                        | `vite.config.ts`, `Dockerfile`, ruta `GET /widget/` del servidor                    |
| Variables CSS            | todas las `--sirvi-*` de `widget/src/tokens.css` (la web puede sobrescribirlas en el elemento)                                                                                        | `tokens.css`, README                                                                |
| Claves de `localStorage` | `sirvi-feedback:learner-id` y `sirvi-feedback:<courseId>:asked:<momento>`                                                                                                             | `feedback-triggers.ts`                                                              |
| Petición del chat        | `POST` a `endpoint` con `{ context, messages }`; el contexto lleva `moment`, `courseId`, `courseName?`, `moduleId?`, `moduleName?`, `conversationId`, `learnerId` (los dos ids, UUID) | `feedback-client.ts`                                                                |
| Petición de eventos      | `POST` a `…/events` (el `endpoint` con `/chat` cambiado por `/events`) con `{ type, courseId, learnerId, moment, moduleId?, conversationId? }`                                        | `feedback-client.ts`                                                                |
| Respuesta del chat       | `{ reply, feedback, conversationComplete }` y los códigos de error del README                                                                                                         | servidor                                                                            |

El nombre «Sirvi» está en casi todo esto a propósito: el repositorio se llama Feedback Chatbot, pero **estos identificadores no se renombran**.

## Cómo actuar

El objetivo es **hacer lo que pide el usuario sin romper a quien ya incrusta el widget**. Casi siempre hay una forma compatible: un alias, una migración o un campo opcional. Impleméntala tú; no te pares a preguntar si existe esa forma compatible.

Detente y pregunta solo cuando no haya ninguna forma compatible (ver «Cuando no hay forma compatible»). Negarse o entregar solo una propuesta cuando sí la había deja al usuario sin lo que pidió.

## Reglas

1. **Añadir es seguro.** Un atributo, método, evento, endpoint o variable nuevos son opcionales y con valor por defecto. Una web que no los use sigue funcionando igual.
2. **Renombrar = nombre nuevo + alias del viejo.** Registra los dos (etiqueta, global, evento o variable CSS) y añade un test que demuestre que el nombre viejo sigue funcionando. Nunca quites el viejo en el mismo cambio.
3. **Cambiar claves de `localStorage` = migración.** Si cambian, lee primero la clave nueva y, si no existe, la vieja; escribe en la nueva. No borres las viejas: un script cacheado en el navegador puede seguir leyéndolas. Sin migración, cada alumno vuelve a ver las invitaciones ya descartadas y su `learnerId` cambia, y se pierde la unión de sus conversaciones. Pon un test para el `learnerId` y otro para una invitación ya descartada.
4. **Registrar dos veces es inocuo.** `defineSirviFeedback` comprueba `customElements.get`; cargar el script dos veces no debe fallar. Mantenlo, también para los alias.
5. **El bundle sigue siendo un solo fichero** y no depende de nada de la página: sin más globales que `window.SirviFeedback` (y sus alias) y sin leer estilos de la página (Shadow DOM).
6. **Compatibilidad entre widget y servidor.** Un servidor nuevo debe aceptar el widget viejo, porque las webs cachean el script. Un campo nuevo que el servidor exija rompe a todos los incrustados: ponlo opcional o acepta su ausencia. Prefiere un endpoint o un campo nuevos a reutilizar uno existente con otro significado. Hoy los ids (`conversationId`, `learnerId`) ya son obligatorios; no endurezcas más.
7. **Los eventos de uso nunca bloquean al alumno.** Fallan en silencio (sin red, bloqueadores). No lances errores ni muestres mensajes por ellos.
8. **No cambies el significado** de `theme`, de `moment` (`course-start`, `module-completed`, `open-conversation`) ni de los tipos de evento (`invitation-shown`, `invitation-dismissed`, `chat-opened`): alimentan las métricas.
9. **Documenta lo que añades o renombras** en el README y en `docs/index.html`, que es lo que leen quienes incrustan el widget. En un renombrado, di que el nombre viejo sigue funcionando.
10. **Explica el impacto en tu respuesta**: qué sigue funcionando para las webs y los alumnos que ya lo usan, y qué cambia para ellos.

## Cuando no hay forma compatible

Si de verdad no hay alias, migración ni campo opcional posible:

1. No lo implementes. Explica por qué y qué se rompería, y pide confirmación al responsable del repositorio.
2. Si lo confirma: mantén lo antiguo como alias durante un periodo, avisa en el README y en `docs/index.html` de cómo migrar, y pon un test por cada superficie tocada.

## Tests

Cada superficie de la tabla tiene (o debe tener) un test en `widget/src/*.test.ts` que la fije por la interfaz pública: renderizar la etiqueta con atributos HTML, lanzar los eventos del `window`, comprobar el cuerpo de las peticiones y las claves de `localStorage`. Si cambias algo de la tabla, el test que falla es el aviso: actualízalo solo cuando el cambio sea una ruptura aceptada.

## Antes de terminar

Desde `widget/`:

1. `npm run format:check`, `npm run typecheck` y `npm test`.
2. `npm run build` y comprueba que `dist/sirvi-feedback.js` existe y sigue siendo un único fichero.
3. Si tocaste el cuerpo de una petición, verifica que el servidor lo acepta: `cd ../server && go test -race ./...`.
4. Actualiza el README y `docs/index.html` si cambió algo de la tabla.
