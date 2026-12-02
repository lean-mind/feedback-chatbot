# Tokens del widget de feedback

Fuente de verdad en el código: `widget/src/tokens.css`. Este documento describe los valores actuales. Si difieren, actualiza el que corresponda y deja ambos iguales.

Los valores oscuros son los de `:host` (tema por defecto). Los claros van bajo `:host([theme='light'])`.

## Superficies y bordes

| Token                    | Oscuro    | Claro     | Uso                                         |
| ------------------------ | --------- | --------- | ------------------------------------------- |
| `--sirvi-canvas`         | `#0e101b` | `#f7f8fc` | Fondo base; también el borde de la insignia |
| `--sirvi-header`         | `#111321` | `#eef0f8` | Cabecera del panel                          |
| `--sirvi-surface`        | `#191c2d` | `#ffffff` | Panel y tarjetas                            |
| `--sirvi-surface-raised` | `#202338` | `#eef0f8` | Burbujas, invitación, fondo de `disabled`   |
| `--sirvi-border`         | `#2b2f46` | `#d9dceb` | Separadores y bordes (decorativo, no AA)    |

## Texto

| Token                   | Oscuro    | Claro     | Uso                                      |
| ----------------------- | --------- | --------- | ---------------------------------------- |
| `--sirvi-text`          | `#f4f3ff` | `#14172b` | Texto principal                          |
| `--sirvi-text-muted`    | `#b6b6ca` | `#50567a` | Texto secundario                         |
| `--sirvi-text-disabled` | `#76798e` | `#8c91ad` | Solo elementos `disabled` (exento de AA) |

## Acento (marca y acción)

| Token                 | Oscuro    | Claro     | Uso                                        |
| --------------------- | --------- | --------- | ------------------------------------------ |
| `--sirvi-accent`      | `#c08aff` | `#5046e5` | Botón de enviar, hover de bordes, insignia |
| `--sirvi-accent-soft` | `#2a1e4d` | `#eeedff` | Fondo de elemento seleccionado o chip      |
| `--sirvi-on-accent`   | `#0e101b` | `#ffffff` | Texto sobre `--sirvi-accent`               |
| `--sirvi-focus`       | `#e1bdff` | `#5046e5` | `outline` de `:focus-visible`              |

## Mascota

| Token               | Oscuro    | Claro     | Uso                 |
| ------------------- | --------- | --------- | ------------------- |
| `--sirvi-mascot-bg` | `#f4f3ff` | `#14172b` | Fondo del lanzador  |
| `--sirvi-mascot-fg` | `#0e101b` | `#ffffff` | Trazo de la mascota |

## Tipografía y capas

| Token             | Valor                                                                                        |
| ----------------- | -------------------------------------------------------------------------------------------- |
| `--sirvi-font`    | `Inter, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif` |
| `--sirvi-z-index` | `2147483000`                                                                                 |

## Pares verificados (ratio de contraste)

Calculados con la fórmula de luminancia relativa de WCAG 2.x. Los pares de texto normal superan 4.5:1.

| Par                                 | Oscuro | Claro |
| ----------------------------------- | ------ | ----- |
| `text` sobre `surface`              | 15.35  | 17.69 |
| `text` sobre `canvas`               | 17.24  | 16.67 |
| `text-muted` sobre `surface`        | 8.46   | 7.11  |
| `text-muted` sobre `surface-raised` | 7.75   | 6.25  |
| `on-accent` sobre `accent`          | 7.51   | 6.27  |
| `accent` sobre `surface`            | 6.68   | 6.27  |
| `accent` sobre `accent-soft`        | 5.98   | 5.43  |
| `focus` sobre `surface`             | 10.38  | 6.27  |
| `mascot-fg` sobre `mascot-bg`       | 17.24  | 17.69 |

**Hueco conocido:** `--sirvi-border` sobre `surface` da 1.28 (oscuro) y 1.36 (claro). Sirve de separador, no de borde de control (mínimo 3:1).

## Añadir un token

1. Define el valor oscuro en `:host` y el claro en `:host([theme='light'])` de `widget/src/tokens.css`.
2. Comprueba el contraste del par de uso real (4.5:1 texto, 3:1 UI).
3. Añade la fila a la tabla de arriba y, si procede, a los pares verificados.
4. Si las webs anfitrionas pueden sobrescribirlo, documéntalo en el README.
