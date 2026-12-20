# pdfutils

Clon de iLovePDF como app de escritorio: rápida, ligera y **100 % offline**.
Sin servidor, sin cuentas y sin telemetría — tus archivos nunca salen de tu
equipo.

## Herramientas

- **Organizar:** unir, dividir (rangos o página a página), organizar
  páginas, rotar, extraer páginas
- **Optimizar:** comprimir (pdfcpu; Ghostscript opcional)
- **Convertir:** PDF ↔ imágenes, PDF → Word y PowerPoint (sin dependencias),
  Office → PDF (LibreOffice o ArtCraft), OCR de imágenes y PDF escaneados (Tesseract)
- **Editar:** marca de agua, numerar páginas, metadatos
- **Seguridad:** proteger y desbloquear con contraseña

Las herramientas con dependencia externa se detectan al arrancar y se
muestran deshabilitadas si falta el binario. Cada idioma del OCR es un paquete
del sistema: para español, `tesseract-data-spa` en Arch o `tesseract-ocr-spa`
en Debian y Ubuntu.

## Stack

- [Wails v2](https://wails.io) (Go + webview del sistema)
- [pdfcpu](https://github.com/pdfcpu/pdfcpu) como motor PDF (Apache 2.0)
- Svelte 5 + TypeScript + Vite en el frontend, con pdf.js para el render de páginas

## Desarrollo

Requisitos: Go 1.25+, Node 22+, `libgtk-3-dev` + `libwebkit2gtk-4.1-dev`,
y `upx` en el PATH para el release (comprime el binario de ~18 MB a ~7 MB).

```sh
wails dev -tags webkit2_41          # app con hot reload
scripts/build-release.sh            # binario de release (build/bin/pdfutils)
scripts/build-appimage.sh           # AppImage (build/bin/pdfutils-x86_64.AppImage)
go test ./...                       # tests de Go
cd frontend && npm test             # tests del frontend
scripts/perf/measure.sh             # presupuestos de rendimiento
```

El tag `webkit2_41` selecciona WebKitGTK 4.1 (Wails busca 4.0 por defecto).

## Instalación y actualizaciones

Descarga `pdfutils-x86_64.AppImage` del [último release](https://github.com/Mfarro1522/pdfutils/releases/latest)
e intégralo con [Gear Lever](https://github.com/mijorus/gearlever). El AppImage lleva
incrustada la información de actualización (`gh-releases-zsync`), así que Gear Lever
detecta solo las versiones nuevas. Necesita `webkit2gtk-4.1` en el sistema.

Las versiones salen con [release-please](https://github.com/googleapis/release-please-action).
Cada push a `main` actualiza un PR de release con la siguiente versión, calculada a
partir de los commits convencionales (`fix:` sube el parche y `feat:` la versión menor),
y con su `CHANGELOG.md`. Para publicar, se hace merge de ese PR: el workflow
`release.yml` crea el tag, pasa el CI completo, construye el AppImage y su `.zsync` y
publica el release. La configuración está en `release-please-config.json` y
`.release-please-manifest.json`.

## Documentación

- [`PLAN.md`](PLAN.md) — objetivo, decisiones y fases
- [`docs/architecture.md`](docs/architecture.md) — capas y contrato `Tool`
- [`docs/code-quality.md`](docs/code-quality.md) — reglas de código y CI
- [`docs/design.md`](docs/design.md) — navegación, tokens y accesibilidad
- [`docs/perf-baseline.md`](docs/perf-baseline.md) — presupuestos de rendimiento
