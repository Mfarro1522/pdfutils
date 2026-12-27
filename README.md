# pdfutils

Clon de iLovePDF como app de escritorio para Linux y Windows: rápida, ligera y
**100 % offline**.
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
en Debian y Ubuntu; en Windows se marca en el instalador de Tesseract.
En Windows basta con instalar Ghostscript, LibreOffice, ArtCraft o Tesseract en su
carpeta habitual: no hace falta añadirlos al PATH.

## Stack

- [Wails v2](https://wails.io) (Go + webview del sistema)
- [pdfcpu](https://github.com/pdfcpu/pdfcpu) como motor PDF (Apache 2.0)
- Svelte 5 + TypeScript + Vite en el frontend, con pdf.js para el render de páginas

## Desarrollo

Se puede desarrollar en Linux y en Windows. En ambos hacen falta Go 1.26+, Node 22+ y
la CLI de Wails (`go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.0`).

| | Linux | Windows |
|---|---|---|
| Requisitos propios | `libgtk-3-dev` + `libwebkit2gtk-4.1-dev`; `upx` para el release (de ~18 MB a ~7 MB) | WebView2 (viene con Windows 11); Git Bash para los scripts; [NSIS 3.13+](https://nsis.sourceforge.io) en el PATH para el instalador |
| App con hot reload | `wails dev -tags webkit2_41` | `wails dev` |
| Release | `scripts/build-release.sh` y `scripts/build-appimage.sh` | `scripts/build-windows.sh` |
| Resultado en `build/bin/` | `pdfutils-x86_64.AppImage` | `pdfutils-windows-amd64-setup.exe` |

```sh
cd frontend && npm ci && npm run build   # una vez: main.go incrusta frontend/dist
go test ./...                            # tests de Go
cd frontend && npm test                  # tests del frontend
scripts/perf/measure.sh                  # presupuestos de rendimiento (solo Linux)
```

El tag `webkit2_41` selecciona WebKitGTK 4.1 (Wails busca 4.0 por defecto).
`scripts/build-windows.sh` está escrito para funcionar también en Linux con `makensis`.

## Instalación y actualizaciones

**Windows 10 y 11 (x64).** Descarga `pdfutils-windows-amd64-setup.exe` del
[último release](https://github.com/Mfarro1522/pdfutils/releases/latest) y ejecútalo.
Se instala solo para tu usuario, sin permisos de administrador, y se desinstala desde
Configuración → Aplicaciones. No está firmado, así que SmartScreen avisará: «Más
información» → «Ejecutar de todas formas». Si falta WebView2, el instalador lo descarga
de Microsoft; es lo único que usa la red. Para actualizar, ejecuta el instalador nuevo.

**Linux.** Descarga `pdfutils-x86_64.AppImage` del [último release](https://github.com/Mfarro1522/pdfutils/releases/latest)
e intégralo con [Gear Lever](https://github.com/mijorus/gearlever). El AppImage lleva
incrustada la información de actualización (`gh-releases-zsync`), así que Gear Lever
detecta solo las versiones nuevas. Necesita `webkit2gtk-4.1` en el sistema.

Las versiones salen con [release-please](https://github.com/googleapis/release-please-action).
Cada push a `main` actualiza un PR de release con la siguiente versión, calculada a
partir de los commits convencionales (`fix:` sube el parche y `feat:` la versión menor),
y con su `CHANGELOG.md`. Para publicar, se hace merge de ese PR: el workflow
`release.yml` crea el tag, pasa el CI completo, construye el AppImage y su `.zsync`,
añade el instalador de Windows que construyó y probó el CI, y publica el release. La
configuración está en `release-please-config.json` y `.release-please-manifest.json`.

## Documentación

- [`PLAN.md`](PLAN.md) — objetivo, decisiones y fases
- [`docs/architecture.md`](docs/architecture.md) — capas y contrato `Tool`
- [`docs/code-quality.md`](docs/code-quality.md) — reglas de código y CI
- [`docs/design.md`](docs/design.md) — navegación, tokens y accesibilidad
- [`docs/perf-baseline.md`](docs/perf-baseline.md) — presupuestos de rendimiento
