---
name: brand-ui-system
description: Aplica el sistema de diseño de Feedback Chatbot (AI Dev Labs) al widget y a las páginas HTML de docs/. Se activa al crear o modificar componentes Vue (.vue) del widget, SirviFeedback.css, tokens.css, docs/*.html, widget/index.html, temas claro/oscuro o variables --sirvi-*. Garantiza tokens semánticos, estados interactivos completos y contraste WCAG AA dentro del Shadow DOM.
---

# Brand UI System — Feedback Chatbot

Sistema de diseño del widget y de las páginas de `docs/`. El widget (`widget/`, Vue 3 + `<script setup lang="ts">`, compilado como Custom Element con Shadow DOM). Los estilos son **CSS nativo con variables**. No se usa Tailwind.

Las páginas HTML sueltas (`docs/index.html`, `docs/guia-conectar-modelo.html`, la demo `widget/index.html` y la plantilla del dashboard `server/internal/dashboard/dashboard.html.tmpl`, que un test compara con `docs/index.html`) usan **los mismos tokens `--sirvi-*`**, definidos en un bloque `:root` al inicio del `<style>` de **cada página**, idéntico en todas. Van en línea, no en un `.css` aparte, para que cada HTML se vea bien abierto suelto (visores de GitHub, móvil, adjuntos). Las páginas no declaran más colores.

El widget se incrusta en páginas ajenas, así que **todo vive dentro del shadow root**: los tokens se declaran en `widget/src/tokens.css` bajo `:host`, no en la página anfitriona.

## Cuándo usarla

- Al crear o editar un `.vue` del widget o `widget/src/SirviFeedback.css`.
- Al tocar `widget/src/tokens.css`, el tema claro/oscuro o cualquier variable `--sirvi-*`.
- Al crear o editar una página de `docs/`.
- Al revisar un componente en busca de colores hardcodeados o estados que faltan.

No es para el frontend del curso.

## Identidad en una vista

- **Tema oscuro por defecto.** El claro se activa con el atributo `theme="light"` en `<sirvi-feedback>` (`:host([theme='light'])`).
- **Paleta oficial de AI Dev Labs** (brandboard LeanMind), la de la skill `brand-ui-system` del curso, con prefijo `--sirvi-`. Si esa skill cambia, esta se actualiza a lo que diga ella (ver `references/tokens.md`).
- **Turquesa** (`--sirvi-accent`: `#3AB2C1` en oscuro, `#06707E` en claro) = marca y acción: botón de enviar, indicador de novedad, bordes al pasar el ratón. Superficies de carbón (oscuro) y crema (claro).
- **Amarillo** (`--sirvi-highlight`) = didáctico: indicador lateral de avisos. **Verde esmeralda** (`--sirvi-success`) = éxito; no es de marca.
- **Sans-serif** vía `--sirvi-font`: `'Helvetica Neue', Helvetica, Arial` con fallbacks del sistema. No se usa Inter. No hay tipografía monoespaciada.
- La mascota usa su propio par de tokens (`--sirvi-mascot-bg`, `--sirvi-mascot-fg`) y se pinta solo con `currentColor`. Es el robot oficial del logo de Sirviendo Código (un único dibujo; ojos y `</>` son huecos), no lo redibujes: si cambia el logo, actualiza `ServingCodeMascot.vue` y las copias de `docs/*.html` con el nuevo trazo.
- Las páginas anfitrionas pueden sobrescribir cualquier token en el elemento: `sirvi-feedback { --sirvi-accent: #7c3aed; }`. Por eso los componentes **nunca** asumen un valor concreto.

## Reglas obligatorias

### 1. Sin colores literales fuera de `tokens.css`

En `.vue` y en `SirviFeedback.css` **no escribas** `#hex`, `rgb()`, `rgba()`, `hsl()` ni nombres de color (`white`, `red`). Usa `var(--sirvi-...)`.

```css
/* Mal */
.send {
  background: #3ab2c1;
  color: white;
}
/* Bien */
.send {
  background: var(--sirvi-accent);
  color: var(--sirvi-on-accent);
}
```

- Para transparencias usa `color-mix(in srgb, var(--sirvi-accent) 20%, transparent)`.
- Los iconos SVG usan `currentColor` o `var(--sirvi-...)`.
- Única excepción: las definiciones de los tokens en `widget/src/tokens.css` y el bloque `:root` de las páginas de `docs/`, y los ejemplos de código que enseñan cómo sobrescribir una variable.

### 2. Token que falta: se propone, no se hardcodea

1. Busca primero en `references/tokens.md` un token existente que sirva.
2. Si no hay ninguno, añádelo con valor oscuro y claro y comprueba el contraste: en `widget/src/tokens.css` (`:host` y `:host([theme='light'])`) si lo usa el widget, o en el bloque de tokens de **todas** las páginas de `docs/` (`:root`, `:root[data-theme='light']` y el bloque `prefers-color-scheme`) si solo lo usan las páginas.
3. Añádelo a `references/tokens.md` y menciónalo en tu resumen.
4. Si el token forma parte de lo que las webs anfitrionas pueden sobrescribir, es contrato público: documéntalo en el README.

Nombra los tokens por **función** (`--sirvi-accent`), nunca por apariencia (`--sirvi-purple`).

### 3. Estados de todo elemento interactivo

Botones, enlaces, inputs y cualquier elemento con `tabindex` definen siempre:

| Estado          | Regla                                                                                                                                                                                                                                                           |
| --------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `hover`         | Cambia fondo o borde con un token (`--sirvi-accent`, `--sirvi-surface-raised`).                                                                                                                                                                                 |
| `focus-visible` | `outline: 2px solid var(--sirvi-focus); outline-offset: 2px`. Nunca `outline: none` sin sustituto. En el widget, `tokens.css` ya lo aplica a todo `button` y `[tabindex]`: no lo repitas en cada botón. Defínelo tú en inputs, enlaces y `[role]` interactivos. |
| `disabled`      | `--sirvi-text-disabled` sobre `--sirvi-surface-raised`, `cursor: not-allowed`, sin `hover`.                                                                                                                                                                     |

Aplica `hover` solo cuando el elemento no está deshabilitado: `:hover:not(:disabled)`.

### 4. Preparado para cambiar de tema

- Los componentes **solo leen** tokens. Nunca declaran valores por tema.
- Cada token tiene valor oscuro en `:host` y claro en `:host([theme='light'])`. En las páginas de `docs/`, el claro va en `:root[data-theme='light']`, se repite bajo `@media (prefers-color-scheme: light)` para quien no fije tema y bajo `@media print`, que **siempre** imprime en claro aunque se haya elegido el oscuro.
- Los valores compartidos (`canvas`, `surface`, `accent`…) son los mismos en `tokens.css` y en el bloque de cada página: si cambias uno, cambia todos.
- Elige el token por rol: texto sobre acento → `--sirvi-on-accent`; texto o icono de acento sobre una superficie → `--sirvi-accent-text`; `hover` de un fondo de acento → `--sirvi-accent-hover`. `--sirvi-accent` es para fondos, bordes y líneas, no para texto (en oscuro sobre `surface` da 4.93:1, justo; `accent-text` da 6.20).
- **El amarillo no es un color de texto** (1.4:1 sobre blanco). Texto sobre `--sirvi-highlight`: `--sirvi-on-highlight`; texto sobre `--sirvi-highlight-soft`: `--sirvi-text`.
- Si un componente solo se ve bien en un tema, falta un token o está mal elegido.

### 5. Contraste WCAG AA

- Texto normal: **4.5:1**. Texto grande (≥18.66px en negrita o ≥24px) e iconos informativos: **3:1**.
- Los pares de `references/tokens.md` ya cumplen AA. Respeta los pares indicados y no mezcles tokens a ojo.
- `--sirvi-border` es solo decorativo (ratio ≈1.2:1): **no** lo uses como único indicador del borde de un control. El borde de un input o de un botón secundario usa `--sirvi-border-strong` (≥3:1).
- No comuniques estado solo con color: añade icono, texto o `aria-*`.

### 6. Páginas de `docs/`

- El bloque de tokens va al inicio del `<style>` y es idéntico en todas las páginas. Después, usa solo `var(--sirvi-...)`. No enlaces un `.css` externo.
- Los enlaces definen `hover` (`--sirvi-text`) y `focus-visible` (`--sirvi-focus`).
- Los diagramas SVG pintan con tokens (`fill: var(--sirvi-surface-raised)`), nunca con colores literales.
- Texto sobre acento: `--sirvi-on-accent`.
- El dashboard (`server/internal/dashboard/dashboard.html.tmpl`) es la excepción: abre en **claro** aunque el sistema sea oscuro (`<html data-theme="light">`), porque es un informe que se lee y se imprime; el botón y la elección guardada en `localStorage` siguen mandando. El bloque de tokens no cambia.
- Cada página lleva un botón «Cambiar a tema claro/oscuro» (`[data-theme-toggle]`) en `.theme-bar`: nace `hidden` y lo muestra un script en línea, así que sin JavaScript no hay un botón muerto y la página sigue el tema del sistema. Guarda la elección en `localStorage` (`sirvi-theme`). En la demo del widget también cambia el atributo `theme` de `<sirvi-feedback>`.

### 7. Shadow DOM

- No dependas de estilos de la página anfitriona: `:host` empieza con `all: initial`. Todo lo que necesites (fuente, tamaño, interlineado) se declara dentro.
- No uses selectores globales (`body`, `html`, `:root`): dentro del shadow root no apuntan a nada útil.
- El `z-index` del widget sale de `--sirvi-z-index`; no pongas otros valores arbitrarios.

## Antes de terminar

1. `grep -nE "#[0-9a-fA-F]{3,8}\b|rgba?\(|hsla?\(" widget/src/*.vue widget/src/SirviFeedback.css docs/*.html` no devuelve nada, salvo ejemplos de código que muestran cómo sobrescribir una variable.
2. Cada selector interactivo tiene `hover`, `focus-visible` y `disabled`.
3. Revisaste el widget con `theme="light"` y las páginas con `data-theme="light"` y sin él.
4. Desde `widget/`: `npm run format:check`, `npm run typecheck` y `npm test`.

## Referencias

- `references/tokens.md`: tabla completa de variables, valores por tema y pares con contraste verificado.
