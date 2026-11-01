# Criterios de diseño (UI/UX)

## Principios

1. **Fácil:** cualquier operación se completa en ≤ 3 pasos: elegir herramienta → soltar archivos → pulsar la acción.
2. **Rápida a la vista:** la UI responde al instante. Mientras Go procesa se muestra un spinner y la ventana no se congela.
3. **Ligera:** sin animaciones pesadas, sin fuentes descargadas (se usa la fuente del sistema) y sin librerías de componentes.
4. **Segura:** nunca sobrescribe un archivo. Siempre muestra dónde quedó el resultado.

## Navegación

- **Inicio:** grid de tarjetas de herramientas, como en iLovePDF. Cada tarjeta lleva icono, nombre y una descripción de una línea.
  - Las tarjetas de herramientas no disponibles (falta una dependencia externa) aparecen atenuadas, con un tooltip que explica qué instalar.
  - Se pueden agrupar por categoría: Organizar, Optimizar, Convertir, Editar, Seguridad.
- **Vista de herramienta:**
  1. Cabecera con el nombre de la herramienta y un botón para volver.
  2. **DropZone** grande. También se pueden elegir archivos con un diálogo nativo.
  3. **Miniaturas** de páginas o archivos (pdf.js). Se pueden reordenar arrastrando cuando la herramienta lo permite.
  4. Panel de opciones propio de la herramienta, con valores por defecto sensatos.
  5. **Botón de acción** principal fijo abajo a la derecha.
- **Resultado:** mensaje de éxito con la ruta, y botones "Abrir archivo", "Abrir carpeta" y "Procesar otro".

## Design tokens

Viven en `frontend/src/styles/tokens.css` como variables CSS. Los componentes solo usan tokens.

| Grupo | Tokens |
|---|---|
| Color | `--color-bg`, `--color-surface`, `--color-text`, `--color-text-muted`, `--color-primary`, `--color-danger`, `--color-success`, `--color-border` |
| Espaciado | `--space-1`…`--space-8` (escala de 4 px) |
| Tipografía | `--font-sans` (fuente del sistema), `--text-sm`, `--text-base`, `--text-lg`, `--text-xl` |
| Forma | `--radius-sm`, `--radius-md`, `--shadow-sm`, `--shadow-md` |
| Movimiento | `--duration-fast` (120 ms), `--ease` |

- **Modo claro/oscuro:** sigue `prefers-color-scheme` por defecto y se puede forzar desde los ajustes.
- **Color de acento:** un único color primario, rojo coral en la línea de iLovePDF sin copiar su marca.

## Accesibilidad

- Contraste AA como mínimo (4.5:1 en texto).
- Todo es usable con teclado: foco visible, `Enter` ejecuta la acción y `Esc` vuelve.
- La DropZone tiene una alternativa con botón; nunca depende solo de arrastrar.
- Se respeta `prefers-reduced-motion`.

## Textos e i18n

- Idiomas es/en. El idioma inicial es el del sistema.
- Tono directo y corto: "Unir PDF", "Suelta o elige tus archivos".
- Los errores dicen qué pasó y qué hacer: "El archivo está protegido con contraseña. Desbloquéalo primero."

## Archivos de salida

- Se guardan junto al primer archivo de entrada con un sufijo en el idioma de la UI: `informe_unido.pdf`, `informe_comprimido.pdf`, `informe_convertido.docx`, `informe_convertido.pptx`.
- Si el nombre ya existe se añade `(2)`, `(3)`…
- En compresión se muestra el tamaño antes y después y el porcentaje ahorrado.
