# Instrucciones para agentes: widget

Web Component `<sirvi-feedback>` hecho con Vue 3 (`<script setup lang="ts">`), compilado a un único `sirvi-feedback.js`. Vive en un Shadow DOM, dentro de webs ajenas.

**Antes de tocar nada, lee las skills que apliquen:**

- [`brand-ui-system`](../.agents/skills/brand-ui-system/SKILL.md): componentes `.vue`, CSS, tokens `--sirvi-*`, temas claro/oscuro, contraste.
- [`widget-public-contract`](../.agents/skills/widget-public-contract/SKILL.md): atributos, eventos, `window.SirviFeedback`, claves de `localStorage` y cuerpo de las peticiones. Es contrato público: otras webs ya lo incrustan y no podemos avisarlas.

## Cómo trabajar aquí

- Añadir es seguro; renombrar, quitar o cambiar el significado de algo público, no. Ante la duda, mira la tabla de la skill de contrato.
- Estilos en CSS nativo con variables, dentro del shadow root (`src/tokens.css`). Sin Tailwind ni estilos en la página anfitriona.
- Todo estado interactivo (hover, foco, desactivado) con contraste WCAG AA. El teclado y el lector de pantalla cuentan: ver [`docs/widget.md`](../docs/widget.md).
- Tests primero (Vitest + Testing Library). Prueba el comportamiento por la interfaz pública, no los detalles internos.
- Si cambias un atributo, un evento o un token, actualiza [`docs/widget.md`](../docs/widget.md) y la guía [`docs/integracion.html`](../docs/integracion.html) en el mismo commit.
- Nada de claves de API ni datos de alumnos en el código, los tests o los logs.

## Comandos

```bash
npm --prefix widget ci            # si falta node_modules
npm --prefix widget test          # Vitest
npm --prefix widget run typecheck
npm --prefix widget run format:check
npm run dev                       # desde la raíz: servidor + demo en http://127.0.0.1:5180
npm run check                     # desde la raíz: debe pasar antes de dar el trabajo por terminado
```
