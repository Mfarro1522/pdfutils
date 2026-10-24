# Arquitectura

## Principios

1. **Capas simples, no ceremonia.** Tres capas en Go, sin puertos ni adaptadores formales mientras no hagan falta.
2. **Todo local.** Ningún código hace llamadas de red. No hay telemetría, cuentas ni actualizaciones automáticas.
3. **El núcleo no depende de binarios externos.** Ghostscript, LibreOffice y Tesseract son opcionales y se detectan al ejecutarse.
4. **Una herramienta = un módulo.** Añadir una herramienta no debe obligar a tocar las demás.

## Vista general

```
┌──────────────────────── Frontend (Svelte 5 + TS) ────────────────────────┐
│  routes/Home (grid)  →  routes/Tool/<id>  →  components (DropZone,       │
│  Thumbnails, ActionBar…)   ·   lib/pdfjs (render)   ·   lib/i18n          │
└───────────────────────────────┬──────────────────────────────────────────┘
                                │ bindings Wails (promesas)
┌───────────────────────────────▼──────────────────────────────────────────┐
│ app/            Bindings expuestos a la UI. Valida entrada, llama a tools │
│ internal/tools/ Una carpeta por herramienta, todas implementan Tool       │
│ internal/pdf/   Adaptador sobre pdfcpu (único paquete que lo importa)     │
│ internal/ext/   Detección e invocación de binarios externos opcionales    │
│ internal/fsout/ Nombres de salida con sufijo, sin sobrescribir            │
└──────────────────────────────────────────────────────────────────────────┘
```

## Estructura de carpetas

```
pdfutils/
├── main.go                 # arranque Wails
├── app/                    # bindings: App struct y métodos públicos
├── internal/
│   ├── tools/
│   │   ├── tool.go         # interfaz Tool y registro
│   │   ├── run.go          # reservación de salidas compartida
│   │   └── <herramienta>/  # una carpeta por herramienta (merge, split,
│   │                       # compress, rotate, organize, extract,
│   │                       # images, watermark, pagenumbers, protect,
│   │                       # unlock, metadata, office, ocr)
│   ├── pdf/                # wrapper de pdfcpu
│   ├── ext/                # ghostscript, libreoffice, tesseract, xdg-open
│   ├── fsout/              # rutas de salida (reservación atómica)
│   └── testpdf/            # generador de PDFs de prueba
├── scripts/                # gen-testdata, build-release, build-appimage…
├── testdata/               # PDFs de muestra para tests
├── frontend/
│   └── src/
│       ├── routes/         # Home, Tool
│       ├── components/     # DropZone, Thumbnails, FileList, ActionBar…
│       ├── tools/          # catálogo y vistas de UI por herramienta
│       ├── lib/            # pdfjs, i18n, filesvc, run (bindings tipados)
│       └── styles/         # tokens.css, base.css
└── docs/
```

## Contrato `Tool`

```go
type Tool interface {
    ID() string                 // "merge", "split"…
    Available() bool            // false si falta una dependencia externa
    Run(req Request) (Result, error)
}
```

- `Request` lleva las rutas de entrada y las opciones propias de la herramienta.
- `Result` devuelve las rutas generadas.
- Las herramientas se registran en `tools.Registry`. La UI pide la lista con `Available()` para desactivar las tarjetas que no se pueden usar.

## Flujo de una operación

1. El usuario suelta archivos en la DropZone. pdf.js genera las miniaturas en el frontend.
2. La UI llama a `app.Run(toolID, request)`. Es **síncrono en Go**: la promesa de Wails mantiene la UI viva y muestra un spinner.
3. `app` valida la entrada y delega en la herramienta, que usa `internal/pdf` o `internal/ext`.
4. `fsout` escribe junto al primer archivo de entrada con un sufijo (`_unido`, `_comprimido`…). Si el nombre ya existe añade `(2)`, `(3)`…; nunca sobrescribe.
5. La UI muestra el resultado con los botones "Abrir archivo" y "Abrir carpeta".

**Excepción:** PDF → imagen se renderiza con pdf.js en el frontend. Go solo recibe los bytes para escribirlos a disco mediante `fsout`.

**Contrato de transporte:** Wails serializa los `[]byte` de Go como
cadena base64 en ambas direcciones. El frontend codifica/decodifica
explícitamente en `lib/base64.ts`; nada del resto del código toca los
bindings de bytes directamente.

## Dependencias externas opcionales

| Binario | Herramientas | Detección |
|---|---|---|
| `gs` (Ghostscript) | Compresión avanzada | `exec.LookPath` al arrancar |
| `soffice` (LibreOffice) | Office ↔ PDF | `exec.LookPath` |
| `tesseract` | OCR | `exec.LookPath` |

- Si falta un binario, su herramienta aparece desactivada con un texto que explica cómo instalarlo.
- Se invocan siempre con `exec.Command` y argumentos separados, nunca a través de una shell.

## Decisiones registradas

| Decisión | Alternativas descartadas | Motivo |
|---|---|---|
| Wails + Go | Electron, Tauri, PySide6 | Ligereza, Go ya instalado, pdfcpu nativo |
| pdfcpu | qpdf, MuPDF | Go puro, sin cgo, licencia Apache |
| pdf.js para el render | MuPDF (AGPL, cgo), Poppler | Licencia y cero dependencias nativas |
| Svelte 5 | React, vanilla | Bundle mínimo |
| Ejecución síncrona | Jobs async con progreso | Simplicidad; revisar si una operación supera ~3 s de forma habitual |
| AppImage | Flatpak, AUR, .deb | Un archivo, cualquier distro |
| Instalador manual (`scripts/install.sh`) | Paquete del sistema, instalación con sudo | Offline, sin root, desinstalable; la versión sale de `git describe` |
