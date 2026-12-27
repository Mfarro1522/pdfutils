# Criterios de diseño (UI/UX)

## Principios

1. **Fácil:** cualquier operación se completa en ≤ 3 pasos: elegir herramienta → soltar archivos → pulsar la acción.
2. **Rápida a la vista:** la UI responde al instante. Mientras Go procesa se muestra un spinner y la ventana no se congela.
3. **Ligera:** sin animaciones pesadas, sin fuentes descargadas de la red y sin librerías de componentes. Se usa la fuente del sistema; las únicas excepciones son la fuente de píxeles del tema Arcade y la letra manuscrita del tema Papel, ambas incluidas en el binario.
4. **Segura:** nunca sobrescribe un archivo. Siempre muestra dónde quedó el resultado.

## Navegación

- **Inicio:** grid de tarjetas de herramientas, como en iLovePDF. Cada tarjeta lleva icono, nombre y una descripción breve.
  - Las tarjetas de herramientas no disponibles (falta una dependencia externa) aparecen con borde discontinuo y dicen qué instalar.
  - Se agrupan por categoría: Organizar, Optimizar, Convertir, Editar, Seguridad. En ventanas anchas forman filas completas de 5 columnas, sin huecos: cada categoría ocupa tantas columnas como herramientas tiene (un test del catálogo lo vigila). En ventanas de menos de 62rem las categorías se apilan.
- **Vista de herramienta:**
  1. Cabecera fija con un botón para volver, y el icono, el nombre y la descripción de la herramienta.
  2. **DropZone** grande, que se reduce a una franja cuando ya hay archivos. También se pueden elegir archivos con un diálogo nativo. El archivo elegido en las herramientas de un solo archivo se muestra en una tarjeta con su botón para quitarlo.
  3. **Miniaturas** de páginas o archivos (pdf.js). Se pueden reordenar arrastrando o mediante botones accesibles por teclado («mover antes» / «mover después» en páginas; «subir» / «bajar» en listas de archivos).
  4. Panel de opciones propio de la herramienta, con valores por defecto sensatos.
  5. **Botón de acción** principal fijo abajo a la derecha (`ActionBar`). Mientras una operación está en curso (`busy`), aparece el spinner junto a un botón secundario **Cancelar** a la izquierda de la acción principal y se deshabilita el botón **Volver** de la cabecera; los flujos página a página se detienen antes de la página siguiente y abortan el trabajo temporal.
- **Resultado:** mensaje de éxito con la ruta, y botones "Abrir archivo", "Abrir carpeta" y "Procesar otro". Si falla al abrir, muestra el aviso traducido en la propia tarjeta.
- **Errores:** aviso flotante sobre el botón de acción, que se puede cerrar y no desplaza la vista. Los códigos del backend se muestran traducidos en mensajes claros; en fallos genéricos o de binarios externos (`unknown`, `external_failed`) se añade el detalle técnico en texto apagado (`.muted`). Las cancelaciones solicitadas por el usuario no muestran alerta de error.
- **Grupos de opciones excluyentes:** radios nativos con aspecto de control segmentado, para conservar el teclado y la accesibilidad.

## Design tokens

Viven en `frontend/src/styles/tokens.css` como variables CSS. Los componentes solo usan tokens.

| Grupo | Tokens |
|---|---|
| Color | `--color-bg`, `--color-surface`, `--color-sunken`, `--color-raised`, `--color-page`, `--color-text`, `--color-text-muted`, `--color-border`, `--color-border-strong`, `--color-primary`, `--color-danger`, `--color-success`, `--color-warning` (con sus variantes `-soft`, `-hover` y `--color-on-*`), `--color-brand` |
| Categoría | `--cat-organize`, `--cat-optimize`, `--cat-convert`, `--cat-edit`, `--cat-security` (con variante `-soft`) |
| Espaciado | `--space-1`…`--space-8` (escala de 4 px) |
| Tipografía | `--font-sans` (fuente del sistema), `--font-pixel` (solo Arcade), `--font-hand` (solo Papel), `--text-xs`, `--text-sm`, `--text-base`, `--text-lg`, `--text-xl`, `--tracking-tight`, `--tracking-label` |
| Tamaños | `--size-control`, `--size-control-sm`, `--size-tile-sm`, `--size-tile-md`, `--size-tile-lg` |
| Forma | `--radius-sm`, `--radius-md`, `--radius-lg`, `--radius-full`, `--shadow-sm`, `--shadow-md`, `--shadow-lg`, `--ring`, `--sketch-line` (solo Papel) |
| Capas de tema | `--color-canvas`, `--app-backdrop`, `--app-overlay`, `--surface-filter`, `--surface-sheen`, `--text-shadow`, `--actionbar-bg`, `--hatch` (solo Papel) |
| Movimiento | `--duration-fast` (120 ms), `--duration-base` (200 ms), `--duration-spin` (800 ms), `--ease` |

- **Modo claro/oscuro:** sigue `prefers-color-scheme` por defecto.
- **Temas:** el botón de tema de la cabecera los recorre con un clic, sin menú: automático → el modo contrario al del sistema → Terminal → Arcade → Cristal → Papel → automático. El modo igual al del sistema se salta porque se ve idéntico a automático y parecería que el clic no hizo nada. La elección se guarda en `localStorage`, y al cambiar hay un fundido corto salvo con `prefers-reduced-motion`.
- **Color de acción:** un único color primario por tema; en claro y oscuro, rojo coral en la línea de iLovePDF sin copiar su marca. Solo él marca lo que se puede pulsar como acción principal.
- **Tintes de categoría:** cada categoría tiene un tinte que solo decora su icono y su marcador, para localizar herramientas de un vistazo. Nunca se usa en botones.
- **Neutros:** grises cálidos, como el papel. Las páginas de un PDF se muestran siempre en blanco, también en modo oscuro.

## Temas con personalidad

Los colores y las medidas de cada tema son tokens en `tokens.css`. Lo que los tokens no pueden expresar vive en `styles/themes.css`, que no usa literales de color.

| Tema | Carácter | Decisiones que no conviene perder |
|---|---|---|
| **Terminal** | Fósforo verde sobre negro, fuente monoespaciada del sistema, colores ANSI por categoría, líneas CRT, cursor parpadeante, tarjetas que se invierten al seleccionarlas | Sin fuentes añadidas: usa la monoespaciada que haya en el equipo |
| **Arcade** | Menú 8-bit de noche: cielo de estrellas, marcos pixelados, sombras duras, movimiento por pasos, cursor `▶`, barra de ahorro segmentada | Press Start 2P solo en títulos y botones. Nombres de archivo, cifras y nombres de herramienta van en monoespaciada: en fuente de píxeles se leían mal (`15 %` parecía `18 %`) |
| **Cristal** | Ventana translúcida que deja ver el escritorio, superficies con desenfoque y borde de luz, botón principal blanco | El lienzo es al 76 % de opacidad a propósito: es lo que mantiene el texto en AA sobre un fondo de escritorio blanco o gris medio. Si se baja, hay que volver a medir ese peor caso |
| **Papel** | Boceto dibujado a mano con bolígrafo azul sobre una hoja casi blanca: cajas con esquinas irregulares y doble trazo duro, rellenos suaves sombreados a rayas, botón principal de tinta maciza y categorías en tres bolígrafos apagados (rojo, verde, azul) | Patrick Hand solo en títulos, nombres de herramienta y botones: nombres de archivo, cifras y texto de los inputs en `--font-sans` (lección del tema Arcade). Sin filtros SVG (`feTurbulence` y similares): el webview es WebKitGTK y debe verse igual y ser barato. Sombras duras, sin desenfoque ni transparencias. Las páginas de PDF siguen en blanco (`--color-page`) con borde de tinta |

- **Ventana translúcida:** `main.go` crea la ventana con fondo transparente (`WindowIsTranslucent`; en Windows, además, `WebviewIsTransparent` y el material acrílico). Los demás temas pintan un lienzo opaco encima, así que no se ven afectados.
- **Desenfoque:** `backdrop-filter` solo desenfoca el contenido de la propia app. Desenfocar el escritorio depende del compositor; en Windows 11 lo hace el acrílico.
- **Material:** solo las superficies de primer nivel llevan desenfoque. Apilar capas translúcidas destruye la legibilidad, así que lo que va dentro usa tintes planos.
- **Preferencias del sistema:** `prefers-reduced-transparency` y `prefers-contrast: more` vuelven sólido el tema Cristal. Las animaciones de los temas solo existen con `prefers-reduced-motion: no-preference`.

## Accesibilidad

- Contraste AA como mínimo (4.5:1 en texto).
- Todo es usable con teclado: foco visible, `Enter` ejecuta la acción principal habilitada (siempre que el foco no esté en un botón, selector, área de texto o la DropZone) y `Esc` vuelve al inicio.
- Mientras una operación está en curso (`busy`), `Esc` se ignora; si el foco está en un campo de entrada (`input`, `textarea`, `select`), `Esc` únicamente quita el foco de ese campo sin salir de la herramienta.
- En la reordenación por botones de página, el foco permanece en el botón activo de la página recién movida.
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
