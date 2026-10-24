# pdfutils — Plan del proyecto

## Objetivo principal

Construir un clon de iLovePDF como **app de escritorio rápida, ligera y fácil de usar**, que procese todo **100 % en local**: sin servidor, sin cuentas y sin telemetría. La privacidad es el diferenciador frente a iLovePDF.

## Resumen de cómo se hará

| Aspecto | Decisión |
|---|---|
| Plataforma | Linux primero; stack multiplataforma para Windows/macOS más adelante |
| Shell de escritorio | [Wails v2](https://wails.io) (Go + webview del sistema) |
| Motor PDF | [pdfcpu](https://github.com/pdfcpu/pdfcpu) (Go puro, Apache 2.0) |
| Frontend | Svelte 5 + TypeScript + Vite |
| Render de páginas | [pdf.js](https://mozilla.github.io/pdf.js/) en el frontend (miniaturas y PDF→imagen) |
| Estilos | CSS con design tokens (variables CSS), modo claro/oscuro, sin frameworks CSS |
| Dependencias externas | Opcionales (Ghostscript, LibreOffice, Tesseract), detectadas al ejecutarse |
| Ejecución | Síncrona en Go; la UI espera la promesa de Wails mostrando un spinner |
| Salida | Junto al original con sufijo (`_unido`, `_comprimido`…); nunca sobrescribe |
| Distribución | AppImage; mientras tanto, `scripts/install.sh` / `scripts/uninstall.sh` (instalación manual offline en `~/.local`) |
| Idioma | Docs en español, código en inglés, UI con i18n es/en |
| Licencia | MIT (repo privado por ahora) |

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
- Office ↔ PDF (LibreOffice)
- OCR (Tesseract)
- Compresión avanzada (Ghostscript)

### Fase 4 — Pulido y plataformas
Firma, editor simple, builds de Windows y macOS, decidir licencia pública.

Pendiente: la firma digital no la cubre pdfcpu (haría falta una librería
de firma); Windows se puede compilar en cruz desde Linux, macOS requiere
hardware Apple; la licencia pública es decisión del autor. Las tres
herramientas de la Fase 3 se registran siempre y quedan deshabilitadas
con aviso si falta el binario; el OCR acepta imágenes (PNG/JPG/TIFF) —
PDF escaneado → OCR quedará para cuando haya rasterizado en Go.

## Presupuestos de rendimiento

| Métrica | Meta |
|---|---|
| Arranque en frío | < 1 s |
| Tamaño del binario | < 15 MB |
| RAM en reposo (PSS del árbol de procesos) | < 350 MB |
| Unir 10 PDFs de 10 páginas | < 2 s |

Baseline actualizado tras las Fases 1–3: [`docs/perf-baseline.md`](docs/perf-baseline.md).
