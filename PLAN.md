# pdfutils — Plan del proyecto

## Objetivo principal

Construir un clon de iLovePDF como **app de escritorio rápida, ligera y fácil de usar**, que procese todo **100 % en local**: sin servidor, sin cuentas y sin telemetría. La privacidad es el diferenciador frente a iLovePDF.

## Resumen de cómo se hará

| Aspecto | Decisión |
|---|---|
| Plataforma | Linux y Windows 10/11 (x64); macOS descartado |
| Shell de escritorio | [Wails v2](https://wails.io) (Go + webview del sistema) |
| Motor PDF | [pdfcpu](https://github.com/pdfcpu/pdfcpu) (Go puro, Apache 2.0) |
| Frontend | Svelte 5 + TypeScript + Vite |
| Render de páginas | [pdf.js](https://mozilla.github.io/pdf.js/) en el frontend (miniaturas, PDF→imagen, PDF→Office y OCR de PDF) |
| Estilos | CSS con design tokens (variables CSS), modo claro/oscuro, sin frameworks CSS |
| Dependencias externas | Opcionales (Ghostscript, LibreOffice o las CLI de ArtCraft para Office → PDF, Tesseract), detectadas al ejecutarse. PDF → Office no necesita ninguna |
| Ejecución | Síncrona en Go; la UI espera la promesa de Wails mostrando un spinner |
| Salida | Junto al original con sufijo (`_unido`, `_comprimido`…); nunca sobrescribe |
| Distribución | AppImage e instalador de Windows publicados en los releases de GitHub al hacer merge del PR de release que mantiene release-please. El AppImage se instala y actualiza con Gear Lever; el instalador (NSIS, por usuario y sin administrador) se actualiza ejecutando el nuevo. `scripts/install.sh` / `scripts/uninstall.sh` quedan para instalaciones manuales offline en `~/.local` |
| Idioma | Docs en español, código en inglés, UI con i18n es/en |
| Licencia | MIT; repo público (los releases deben verse sin autenticación para que Gear Lever actualice) |

Detalle en:
- [`docs/architecture.md`](docs/architecture.md)
- [`docs/code-quality.md`](docs/code-quality.md)
- [`docs/design.md`](docs/design.md)

## Fases

### Fase 0 — Esqueleto ✅
- `wails init` con plantilla Svelte + TS.
- Estructura de carpetas según `docs/architecture.md`.
- Design tokens, layout base, i18n es/en.
- CI: lint + tests de Go y frontend.
- Medir el baseline de los presupuestos de rendimiento.

### Fase 1 — MVP (6 herramientas) ✅
1. **Unir PDF**
2. **Dividir PDF** (por rangos o una página por archivo)
3. **Comprimir PDF** (pdfcpu `optimize`; con Ghostscript si está disponible)
4. **Rotar PDF** (todas las páginas o una selección)
5. **Organizar páginas** (reordenar y eliminar)
6. **PDF ↔ imágenes** (JPG/PNG → PDF con pdfcpu; PDF → JPG/PNG con pdf.js)

Criterio de salida: las 6 herramientas funcionan, los tests pasan, se cumplen los presupuestos de rendimiento y hay un AppImage generado.

### Fase 2 — Herramientas sin dependencias externas ✅
Marca de agua, numerar páginas, proteger/desbloquear con contraseña, extraer páginas, metadatos.

### Fase 3 — Herramientas con dependencias opcionales ✅
- Office → PDF (LibreOffice o las CLI de ArtCraft)
- OCR (Tesseract)
- Compresión avanzada (Ghostscript)

Las tres herramientas se registran siempre y quedan deshabilitadas con aviso
si falta el binario.

### Fase 4 — PDF → Office y OCR de PDF escaneados ✅
- **PDF → PowerPoint:** una diapositiva por página, con cuadros de texto
  editables en su sitio y las figuras como imágenes.
- **PDF → Word:** párrafos, títulos, listas, cabeceras e imágenes, con el
  texto refluido. Las tablas quedan como texto alineado con tabulaciones;
  convertirlas en tablas reales se hará solo si PDF reales lo piden.
- **OCR de PDF escaneados** (baja prioridad, ya hecho): pdf.js renderiza las
  páginas sin texto y Tesseract las lee. No hace falta rasterizado en Go.

## Decisiones de alcance

| Tema | Decisión | Motivo |
|---|---|---|
| Conversor PDF → Office | Propio (pdf.js + biblioteca estándar de Go) | LibreOffice es pesado y queda solo para Office → PDF |
| Formatos de PDF → Office | Solo Word y PowerPoint | Son los únicos que se usan |
| Firma | Descartada | No se usa; si hiciera falta, la web de Adobe |
| Editor de PDF | Descartado | Los PDF propios salen de un archivo editable |
| macOS | Descartado | No se usa ni se planea usar |
| Windows | Soportado, solo x64 | Se retomó para poder trabajar y usar la app en los dos sistemas; el stack ya lo permitía |
| HTML → PDF y otros formatos | No se hacen | El navegador ya imprime a PDF |
| Licencia y repo | MIT, repo público | Las decisiones siguen los gustos del autor |

## Límites conocidos de PDF → Office

Un PDF solo guarda glifos en posiciones, así que la estructura se deduce:

- Validado con los esquemas ISO 29500, LibreOffice y WebKitGTK; **no probado
  en Word ni PowerPoint reales**.
- Word: una sola columna refluida; las notas al pie quedan como texto donde
  estaban; no se trasladan sombreados, filetes, subrayados, enlaces ni valores
  de formularios; un texto con dos colores y la misma fuente toma uno solo.
- Un diagrama de líneas y flechas sin pie («Figura N») puede perder sus trazos
  en Word; su texto se conserva. En PowerPoint se conserva completo.
- PowerPoint: tablas como un cuadro por celda; una fuente que no esté instalada
  cambia los anchos y puede solapar cuadros.
- Escaneados: el texto hereda los errores del OCR y no tiene negritas ni títulos
  reales. En PowerPoint los cuadros tapan el escaneo y pueden dejar restos de él
  en los bordes.

## Presupuestos de rendimiento

| Métrica | Meta |
|---|---|
| Arranque en frío | < 1 s |
| Tamaño del binario | < 15 MB |
| RAM en reposo (PSS del árbol de procesos) | < 350 MB |
| Unir 10 PDFs de 10 páginas | < 2 s |

Baseline actualizado tras las Fases 1–4: [`docs/perf-baseline.md`](docs/perf-baseline.md).
