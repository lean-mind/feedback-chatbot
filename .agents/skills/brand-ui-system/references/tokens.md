# Tokens del widget de feedback

Esta paleta es la **oficial de AI Dev Labs** (brandboard LeanMind 2024). La fuente de verdad es la skill `brand-ui-system` del repositorio del curso (`references/tokens.md` y `frontend/src/styles.css`): aquí solo cambia el prefijo, `--color-*` pasa a `--sirvi-*`. Si los valores difieren, actualiza este fichero, `widget/src/tokens.css` y el bloque `:root` de las páginas a lo que dice la skill del curso.

Los valores oscuros son los de `:host` (tema por defecto). Los claros van bajo `:host([theme='light'])`. Origen de cada valor: **Marca** (color tal cual del brandboard), **Derivado** (mezcla o tono de un color de marca, ajustado para cumplir contraste) y **Extensión** (no existe en el brandboard).

## Paleta de marca (primitivas)

Solo explican el origen. Los componentes **nunca** las usan: usan los tokens semánticos de abajo.

| Primitiva           | Valor     | Grupo      |
| ------------------- | --------- | ---------- |
| `--brand-teal`      | `#3AB2C1` | Primario   |
| `--brand-teal-dark` | `#06707E` | Primario   |
| `--brand-charcoal`  | `#404041` | Primario   |
| `--brand-grey`      | `#D1D0CF` | Neutro     |
| `--brand-cream`     | `#FBF9F3` | Neutro     |
| `--brand-yellow`    | `#FBD84B` | Secundario |

El brandboard no define colores de estado (error, aviso). `--sirvi-error` es una **extensión** nuestra, elegida para AA, pendiente de validar con quien lleve la marca.

## Equivalencias con los nombres de la skill del curso

| Skill del curso                                         | Aquí                                                                                                        |
| ------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------- |
| `--color-bg`                                            | `--sirvi-canvas`                                                                                            |
| `--color-surface`                                       | `--sirvi-surface` (y `--sirvi-header` en el widget)                                                         |
| `--color-surface-raised`                                | `--sirvi-surface-raised`                                                                                    |
| `--color-border`                                        | `--sirvi-border`                                                                                            |
| `--color-border-strong`                                 | `--sirvi-border-strong`                                                                                     |
| `--color-text` y similares                              | `--sirvi-text`, `--sirvi-text-muted`, `--sirvi-text-disabled`                                               |
| `--color-accent` y similares                            | `--sirvi-accent`, `-hover`, `-soft`, `-text`, `--sirvi-on-accent`, `--sirvi-focus` (= `--color-focus-ring`) |
| `--color-success`, `--color-success-soft`               | `--sirvi-success`, `--sirvi-success-soft` (solo páginas)                                                    |
| `--color-highlight`, `-on-highlight`, `-highlight-soft` | `--sirvi-highlight`, `--sirvi-on-highlight`, `--sirvi-highlight-soft` (solo páginas)                        |
| `--color-code-bg`, `--color-code-text`                  | `--sirvi-code-bg`, `--sirvi-code-text` (solo páginas)                                                       |

## Superficies y bordes

| Token                    | Oscuro    | Claro     | Uso                                                                    |
| ------------------------ | --------- | --------- | ---------------------------------------------------------------------- |
| `--sirvi-canvas`         | `#2A2A2B` | `#FBF9F3` | Fondo de página; también el borde de la insignia (Derivado / Marca)    |
| `--sirvi-header`         | `#343435` | `#F1EEE6` | Cabecera del panel (solo widget; Derivado)                             |
| `--sirvi-surface`        | `#343435` | `#FFFFFF` | Panel y tarjetas (Derivado / Blanco)                                   |
| `--sirvi-surface-raised` | `#404041` | `#F1EEE6` | Burbujas, invitación, hover, fondo de `disabled` (Marca / Derivado)    |
| `--sirvi-border`         | `#515153` | `#D1D0CF` | Separadores y bordes de panel, decorativo (Derivado / Marca)           |
| `--sirvi-border-strong`  | `#8E8E91` | `#858483` | Borde de un control: cuadro de texto, botón secundario (3:1; Derivado) |

## Texto

| Token                   | Oscuro    | Claro     | Uso                                      |
| ----------------------- | --------- | --------- | ---------------------------------------- |
| `--sirvi-text`          | `#FBF9F3` | `#404041` | Texto principal (Marca)                  |
| `--sirvi-text-muted`    | `#D1D0CF` | `#6A6A6C` | Texto secundario (Marca / Derivado)      |
| `--sirvi-text-disabled` | `#8A8A8C` | `#A3A2A0` | Solo elementos `disabled` (exento de AA) |

## Acento (marca y acción)

| Token                  | Oscuro    | Claro     | Uso                                                                                     |
| ---------------------- | --------- | --------- | --------------------------------------------------------------------------------------- |
| `--sirvi-accent`       | `#3AB2C1` | `#06707E` | Fondo del botón de enviar, insignia, bordes y líneas (Marca)                            |
| `--sirvi-accent-hover` | `#5CC6D3` | `#055963` | `hover` de elementos con fondo de acento (Derivado)                                     |
| `--sirvi-accent-soft`  | `#20393C` | `#DDF1F3` | Fondo de elemento seleccionado o chip (Derivado)                                        |
| `--sirvi-accent-text`  | `#5CC6D3` | `#06707E` | Texto o icono de acento sobre una superficie: enlaces, «Feedback registrado» (Derivado) |
| `--sirvi-on-accent`    | `#1F1F20` | `#FFFFFF` | Texto sobre `--sirvi-accent` y `--sirvi-accent-hover` (Derivado)                        |
| `--sirvi-focus`        | `#5CC6D3` | `#06707E` | `outline` de `:focus-visible` (Derivado)                                                |

En oscuro el texto sobre el acento es casi negro, porque el blanco sobre `#3AB2C1` no llega a AA.

## Extensión del widget

| Token           | Oscuro    | Claro     | Uso                                                                           |
| --------------- | --------- | --------- | ----------------------------------------------------------------------------- |
| `--sirvi-error` | `#FF9B9B` | `#B91C1C` | Texto de error del chat, siempre con icono ⚠ y `role="alert"` (**Extensión**) |

## Mascota

| Token               | Oscuro    | Claro     | Uso                 |
| ------------------- | --------- | --------- | ------------------- |
| `--sirvi-mascot-bg` | `#FBF9F3` | `#404041` | Fondo del lanzador  |
| `--sirvi-mascot-fg` | `#2A2A2B` | `#FFFFFF` | Trazo de la mascota |

## Solo en las páginas de `docs/`, la demo y el dashboard

| Token                    | Oscuro    | Claro     | Uso                                                                                 |
| ------------------------ | --------- | --------- | ----------------------------------------------------------------------------------- |
| `--sirvi-success`        | `#5ED1A0` | `#1B7350` | Tarjeta «con Sirvi», resultados correctos, marcas de «Qué funciona» (**Extensión**) |
| `--sirvi-success-soft`   | `#24413A` | `#DFF2E9` | Fondo de bloque o etiqueta de éxito (**Extensión**)                                 |
| `--sirvi-highlight`      | `#FBD84B` | `#FBD84B` | Indicador lateral de avisos y bloques didácticos (Marca)                            |
| `--sirvi-on-highlight`   | `#2A2A2B` | `#404041` | Texto sobre `--sirvi-highlight`                                                     |
| `--sirvi-highlight-soft` | `#454027` | `#FEF3C2` | Fondo de avisos; el texto usa `--sirvi-text`                                        |
| `--sirvi-code-bg`        | `#0D1117` | `#0D1117` | Bloques de código, oscuros en ambos temas                                           |
| `--sirvi-code-text`      | `#E6EDF3` | `#E6EDF3` | Texto de código                                                                     |

**El amarillo no es un color de texto:** sobre fondo claro no tiene contraste (1.4:1 sobre blanco). Para texto, `on-highlight` sobre `highlight`, o `text` sobre `highlight-soft`.

El brandboard no tiene verde: el éxito se mantiene en verde esmeralda para que no se confunda con el acento turquesa, pero no es un color de marca y está pendiente de validar.

## Tipografía

| Token             | Valor                                                                      |
| ----------------- | -------------------------------------------------------------------------- |
| `--sirvi-font`    | `'Helvetica Neue', Helvetica, Arial, ui-sans-serif, system-ui, sans-serif` |
| `--sirvi-z-index` | `2147483000`                                                               |

El brandboard lista Neuton, Helvetica Neue y Myriad Pro. Helvetica Neue no es una fuente web: sin instalarla el navegador usa `Helvetica` o `Arial`. Inter no está en el brandboard.

## Pares verificados (ratio de contraste)

Calculados con la fórmula de luminancia relativa de WCAG 2.x. Texto normal ≥4.5:1; bordes de control ≥3:1.

| Par                                         | Oscuro | Claro |
| ------------------------------------------- | ------ | ----- |
| `text` sobre `surface`                      | 11.81  | 10.36 |
| `text` sobre `canvas`                       | 13.62  | 9.84  |
| `text` sobre `surface-raised`               | 9.84   | 8.93  |
| `text-muted` sobre `surface`                | 8.07   | 5.40  |
| `text-muted` sobre `surface-raised`         | 6.72   | 4.66  |
| `on-accent` sobre `accent`                  | 6.52   | 5.79  |
| `on-accent` sobre `accent-hover`            | 8.21   | 8.03  |
| `accent-text` sobre `surface`               | 6.20   | 5.79  |
| `accent-text` sobre `canvas`                | 7.15   | 5.50  |
| `accent-text` sobre `surface-raised`        | 5.17   | 4.99  |
| `accent-text` sobre `accent-soft`           | 6.12   | 4.95  |
| `text` sobre `accent-soft`                  | 11.65  | 8.85  |
| `focus` sobre `surface`                     | 6.20   | 5.79  |
| `success` sobre `surface`                   | 6.58   | 5.81  |
| `success` sobre `surface-raised`            | 5.48   | 5.01  |
| `success` sobre `success-soft`              | 5.87   | 4.98  |
| `on-highlight` sobre `highlight`            | 10.26  | 7.41  |
| `text` sobre `highlight-soft`               | 9.90   | 9.28  |
| `error` sobre `surface`                     | 6.17   | 6.47  |
| `error` sobre `surface-raised`              | 5.14   | 5.58  |
| `mascot-fg` sobre `mascot-bg`               | 13.62  | 10.36 |
| `border-strong` sobre `surface` (UI)        | 3.81   | 3.73  |
| `border-strong` sobre `surface-raised` (UI) | 3.17   | 3.22  |

## Añadir un token

1. Define el valor oscuro en `:host` y el claro en `:host([theme='light'])` de `widget/src/tokens.css`, y en el bloque `:root` de **todas** las páginas si también lo usan.
2. Comprueba el contraste del par de uso real (4.5:1 texto, 3:1 UI).
3. Añade la fila a la tabla de arriba y, si procede, a los pares verificados. Si es un color nuevo que no existe en el brandboard, márcalo **Extensión**.
4. Si las webs anfitrionas pueden sobrescribirlo, documéntalo en el README.
