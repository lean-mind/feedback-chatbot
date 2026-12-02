# Tokens del widget de feedback

Fuente de verdad en el código: `widget/src/tokens.css` (widget) y el bloque `:root` de cada página de `docs/`. Este documento describe los valores actuales. Si difieren, actualiza el que corresponda y deja ambos iguales.

Los valores son la **paleta oficial de AI Dev Labs** (la misma que el frontend del curso), con prefijo `--sirvi-`. Los oscuros son los de `:host` (tema por defecto); los claros van bajo `:host([theme='light'])`.

## Superficies y bordes

| Token                    | Oscuro    | Claro     | Uso                                         |
| ------------------------ | --------- | --------- | ------------------------------------------- |
| `--sirvi-canvas`         | `#0b0d17` | `#f7f8fc` | Fondo base; también el borde de la insignia |
| `--sirvi-header`         | `#131624` | `#eef0f8` | Cabecera del panel                          |
| `--sirvi-surface`        | `#131624` | `#ffffff` | Panel y tarjetas                            |
| `--sirvi-surface-raised` | `#1a1e31` | `#eef0f8` | Burbujas, invitación, fondo de `disabled`   |
| `--sirvi-border`         | `#23273d` | `#d9dceb` | Separadores y bordes (decorativo, no AA)    |

## Texto

| Token                   | Oscuro    | Claro     | Uso                                      |
| ----------------------- | --------- | --------- | ---------------------------------------- |
| `--sirvi-text`          | `#f1f2fa` | `#14172b` | Texto principal                          |
| `--sirvi-text-muted`    | `#a3a8c3` | `#50567a` | Texto secundario                         |
| `--sirvi-text-disabled` | `#6b7090` | `#8c91ad` | Solo elementos `disabled` (exento de AA) |

## Acento (marca y acción)

| Token                  | Oscuro    | Claro     | Uso                                                                                        |
| ---------------------- | --------- | --------- | ------------------------------------------------------------------------------------------ |
| `--sirvi-accent`       | `#635bff` | `#5046e5` | Fondo del botón de enviar, insignia, bordes y líneas. **No como texto** en oscuro (3.83:1) |
| `--sirvi-accent-hover` | `#7c3aed` | `#4338ca` | `hover` de elementos con fondo de acento                                                   |
| `--sirvi-accent-soft`  | `#1e1b4b` | `#eeedff` | Fondo de elemento seleccionado o chip                                                      |
| `--sirvi-accent-text`  | `#a5a0ff` | `#5046e5` | Texto o icono de acento sobre una superficie (enlaces, «Feedback registrado»)              |
| `--sirvi-on-accent`    | `#ffffff` | `#ffffff` | Texto sobre `--sirvi-accent` o `--sirvi-accent-hover`                                      |
| `--sirvi-focus`        | `#a5a0ff` | `#5046e5` | `outline` de `:focus-visible`                                                              |
| `--sirvi-error`        | `#ff8a8a` | `#b91c1c` | Texto de error del chat, siempre con icono ⚠ y `role="alert"` (solo widget)                |

## Solo en las páginas de `docs/`

Las páginas de documentación añaden estos tokens. El widget no los usa.

| Token                    | Oscuro    | Claro     | Uso                                        |
| ------------------------ | --------- | --------- | ------------------------------------------ |
| `--sirvi-teal`           | `#3ab2c1` | `#06707e` | Cajas del servidor en los diagramas        |
| `--sirvi-teal-soft`      | `#12313a` | `#dff3f5` | Fondo de esas cajas                        |
| `--sirvi-success`        | `#34d399` | `#047857` | Tarjeta «con Sirvi», resultados correctos  |
| `--sirvi-highlight`      | `#fbbf24` | `#8a5a00` | Avisos (`.callout`), tarjeta «hoy»         |
| `--sirvi-highlight-soft` | `#2e2410` | `#fcf0d2` | Fondo de avisos                            |
| `--sirvi-code-bg`        | `#0d1117` | `#0d1117` | Bloques de código (oscuros en ambos temas) |
| `--sirvi-code-text`      | `#e6edf3` | `#e6edf3` | Texto de código                            |

## Mascota

| Token               | Oscuro    | Claro     | Uso                 |
| ------------------- | --------- | --------- | ------------------- |
| `--sirvi-mascot-bg` | `#f1f2fa` | `#14172b` | Fondo del lanzador  |
| `--sirvi-mascot-fg` | `#0b0d17` | `#ffffff` | Trazo de la mascota |

## Tipografía y capas

| Token             | Valor                                                                                        |
| ----------------- | -------------------------------------------------------------------------------------------- |
| `--sirvi-font`    | `Inter, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif` |
| `--sirvi-z-index` | `2147483000`                                                                                 |

## Pares verificados (ratio de contraste)

Calculados con la fórmula de luminancia relativa de WCAG 2.x. Los pares de texto normal superan 4.5:1.

| Par                                            | Oscuro | Claro |
| ---------------------------------------------- | ------ | ----- |
| `text` sobre `surface`                         | 16.12  | 17.69 |
| `text` sobre `canvas`                          | 17.36  | 16.67 |
| `text-muted` sobre `surface`                   | 7.66   | 7.11  |
| `text-muted` sobre `surface-raised`            | 7.02   | 6.25  |
| `on-accent` sobre `accent`                     | 4.70   | 6.27  |
| `on-accent` sobre `accent-hover`               | 5.70   | 7.90  |
| `accent-text` sobre `surface`                  | 7.77   | 6.27  |
| `error` sobre `surface`                        | 7.92   | 6.47  |
| `accent-text` sobre `accent-soft`              | 6.91   | 5.43  |
| `accent` sobre `surface` (solo UI, mínimo 3:1) | 3.83   | 6.27  |
| `focus` sobre `surface`                        | 7.77   | 6.27  |
| `mascot-fg` sobre `mascot-bg`                  | 17.36  | 17.69 |

Pares añadidos por las páginas de `docs/`:

| Par                                    | Oscuro | Claro |
| -------------------------------------- | ------ | ----- |
| `accent-text` sobre `canvas` (enlaces) | 8.37   | 5.91  |
| `success` sobre `surface`              | 9.35   | 5.48  |
| `success` sobre `surface-raised`       | 8.57   | 4.82  |
| `highlight` sobre `highlight-soft`     | 9.14   | 5.23  |
| `teal` sobre `teal-soft`               | 5.45   | 5.04  |
| `text` sobre `teal-soft`               | 12.33  | 15.39 |
| `code-text` sobre `code-bg`            | 16.02  | 16.02 |

**Hueco conocido:** `--sirvi-border` sobre `surface` da 1.22 (oscuro) y 1.36 (claro). Sirve de separador, no de borde de control (mínimo 3:1).

## Añadir un token

1. Define el valor oscuro en `:host` y el claro en `:host([theme='light'])` de `widget/src/tokens.css`.
2. Comprueba el contraste del par de uso real (4.5:1 texto, 3:1 UI).
3. Añade la fila a la tabla de arriba y, si procede, a los pares verificados.
4. Si las webs anfitrionas pueden sobrescribirlo, documéntalo en el README.
