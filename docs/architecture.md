# Arquitectura

## Principios

1. **Capas simples, no ceremonia.** Tres capas en Go, sin puertos ni adaptadores formales mientras no hagan falta.
2. **Todo local.** Ningún código hace llamadas de red. No hay telemetría, cuentas ni actualizaciones automáticas.
3. **El núcleo no depende de binarios externos.** Ghostscript, LibreOffice, las CLI de ArtCraft y Tesseract son opcionales y se detectan al ejecutarse.
4. **Una herramienta = un módulo.** Añadir una herramienta no debe obligar a tocar las demás.

## Vista general

```
┌──────────────────────── Frontend (Svelte 5 + TS) ────────────────────────┐
│  routes/Home (grid)  →  routes/Tool/<id>  →  components (DropZone,       │
│  Thumbnails, ActionBar…)   ·   lib/pdfjs (render)   ·   lib/i18n          │
└───────────────────────────────┬──────────────────────────────────────────┘
                                │ bindings Wails (promesas)
┌───────────────────────────────▼──────────────────────────────────────────┐
│ app/            Bindings expuestos a la UI. Valida entrada, cancela ops  │
│                 y sirve /localfile por streaming desde el assetserver    │
│ internal/apperr/ Códigos de error compartidos (E:<code>|<detalle>)       │
│ internal/tools/ Una carpeta por herramienta, todas implementan Tool       │
│ internal/pdf/   Adaptador sobre pdfcpu (único paquete que lo importa)     │
│ internal/ext/   Detección e invocación cancelable de binarios externos   │
│ internal/fsout/ Nombres de salida con sufijo, sin sobrescribir            │
│ internal/spool/ Carpetas temporales de los trabajos página a página       │
└──────────────────────────────────────────────────────────────────────────┘
```

## Estructura de carpetas

```
pdfutils/
├── main.go                 # arranque Wails
├── app/                    # bindings: App struct y métodos públicos
├── internal/
│   ├── apperr/             # códigos de error tipados y formato wire
│   ├── tools/
│   │   ├── tool.go         # interfaz Tool y registro
│   │   ├── run.go          # MoveOver atómico con fallback io.Copy y salida compartida
│   │   └── <herramienta>/  # una carpeta por herramienta (merge, split,
│   │                       # compress, rotate, organize, extract,
│   │                       # images, watermark, pagenumbers, protect,
│   │                       # unlock, metadata, office, pdfoffice, ocr)
│   ├── pdf/                # wrapper de pdfcpu
│   ├── ext/                # ghostscript, libreoffice, artcraft, tesseract; lo propio
│   │                       # de cada sistema, en ext_unix.go y ext_windows.go
│   ├── fakebin/            # dobles de esos binarios para los tests
│   ├── fsout/              # rutas de salida (reservación atómica)
│   ├── spool/              # trabajos página a página en carpetas temporales
│   └── testpdf/            # generador de PDFs de prueba
├── scripts/                # gen-testdata, build-release, build-appimage, build-windows…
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
    Run(ctx context.Context, req Request) (Result, error)
}
```

- `Request` lleva las rutas de entrada y las opciones propias de la herramienta.
- `Result` devuelve las rutas generadas.
- Las herramientas reciben un `context.Context` cancelable. `app.Run`, `ConvertPage` y `OCRPage` crean el contexto de la operación activa; `app.Cancel()` y `Shutdown` lo cancelan antes de cerrar el spool.
- Las herramientas se registran en `tools.Registry`. La UI pide la lista con `Available()` para desactivar las tarjetas que no se pueden usar.
- Los errores que cruzan la frontera de bindings usan `internal/apperr` con formato `E:<code>|<detalle>`, que `frontend/src/lib/errors.ts` traduce al idioma activo. Los códigos son `encrypted`, `wrong_password`, `not_encrypted`, `invalid_pdf`, `not_found`, `invalid_selection`, `unsupported_file`, `dependency_missing`, `external_failed`, `timeout`, `cancelled` y `unknown`. Solo `unknown` y `external_failed` muestran además el detalle en inglés.

## Flujo de una operación

1. El usuario suelta archivos en la DropZone. `filesvc` asigna un `id` único por selección y lee los archivos locales mediante `GET /localfile?path=<abs>`, servido por streaming (`http.ServeContent`) desde `app.FileHandler()` en `assetserver.Options.Handler`; pdf.js genera las miniaturas en el frontend sin copiar el documento por RPC.
2. La UI llama a `app.Run(toolID, request)`. Es **síncrono en Go**: la promesa de Wails mantiene la UI viva, muestra un spinner y habilita «Cancelar» (`app.Cancel()`).
3. `app` valida la entrada y delega en la herramienta, que usa `internal/pdf` o `internal/ext`. Si una suboperación falla o se cancela, limpia sus temporales y salidas parciales.
4. `fsout` escribe junto al primer archivo de entrada con un sufijo (`_unido`, `_comprimido`…). Si el nombre ya existe añade `(2)`, `(3)`…; nunca sobrescribe.
5. La UI muestra el resultado con los botones "Abrir archivo" y "Abrir carpeta".

**Excepción:** PDF → imagen se renderiza con pdf.js en el frontend. Go recibe cada página mediante `SaveImage` para escribirla a disco con `fsout` y registra las rutas creadas en la sesión. Si la conversión se cancela o falla a mitad de camino, el frontend invoca `DiscardImages` para borrar únicamente las rutas de esa lista presentes en el registro de sesión y olvidarlas, sin tocar nunca otros archivos.

**Excepción:** PDF → Word/PowerPoint y OCR de PDF escaneados son trabajos página a página, porque solo el frontend sabe renderizar:

1. `BeginJob` crea una carpeta temporal privada (`internal/spool`). Hay un solo trabajo a la vez; empezar otro descarta el anterior.
2. Por cada página, el frontend llama a `ConvertPage` u `OCRPage`, que la dejan en disco. Así la memoria no crece con la longitud del documento y la UI muestra el progreso.
3. `app.Run` monta la salida con `fsout` y cierra el trabajo. `AbortJob` lo descarta si el usuario falla antes; `Shutdown` limpia lo que quede.

### Conversión PDF → Office

- **Frontend (`lib/pdfextract.ts`, `lib/pageanalysis.ts`):** cada página se renderiza dos veces, con y sin texto. La diferencia da el color real del texto y el texto oculto (capas de OCR); lo que queda sin texto son los gráficos. Las regiones de tinta se clasifican en figuras, fondo o sombreados, sin confundir las tablas con dibujos gracias a que se ignoran los filetes. En Word, la figura absorbe sus etiquetas y, si hay un pie «Figura N», toda la tinta hasta el texto corrido.
- **Go (`internal/tools/pdfoffice`):** recorte X-Y para columnas, líneas, párrafos, títulos, listas, alineación, cabeceras y pies repetidos, párrafos partidos entre páginas, y márgenes. Word recibe el texto refluido; PowerPoint, cada elemento donde estaba.
- **Salida:** los paquetes OOXML se escriben a mano con `archive/zip` y `encoding/xml`. Dos rarezas de LibreOffice marcan el código: no lee entradas `Store` con descriptor de datos (todo va con `Deflate`) y parte las líneas de un cuadro con `wrap="none"` + `spAutoFit` (se usa `noAutofit`).

### OCR de PDF escaneados

El frontend detecta las páginas sin texto y envía a `OCRPage` solo esas, renderizadas a imagen. Tesseract genera un PDF por página; al final, `internal/pdf` extrae del original las páginas que ya tenían texto y las une con las reconocidas, en su orden. Esas páginas no se tocan. Los idiomas se piden a `tesseract --list-langs`, porque dependen del sistema.

**Contrato de transporte:** la lectura de archivos desde disco hacia el frontend se hace por streaming HTTP en `GET /localfile?path=<abs>` (`app.FileHandler()`, con soporte `GET`/`HEAD` y `http.ServeContent`), evitando codificar documentos completos en base64. En sentido inverso (frontend → Go), Wails serializa los `[]byte` de `SaveImage` y `OCRPage` como cadena base64 mediante `lib/base64.ts`.

## Dependencias externas opcionales

| Binario | Herramientas | Carpeta en Windows |
|---|---|---|
| `gs` (Ghostscript; `gswin64c` en Windows) | Compresión avanzada | `gs\gs<versión>\bin` |
| `soffice` (LibreOffice) | Office → PDF | `LibreOffice\program` |
| `wordcraft-cli`, `gridcraft-cli`, `deckcraft-cli` ([ArtCraft](https://getartcraft.com), MIT o Apache 2.0) | Office → PDF | `ArtCraft\<app>` |
| `tesseract` | OCR (imágenes y PDF escaneados). Cada idioma es un paquete del sistema, como `tesseract-data-spa` en Arch; en Windows se elige en su instalador | `Tesseract-OCR` |

- **Detección**, en cada consulta: `exec.LookPath` y, en Windows, también las carpetas de la tabla dentro de `%ProgramFiles%`, `%ProgramFiles(x86)%` y `%LOCALAPPDATA%\Programs`, porque esos instaladores no tocan el PATH. Los `.bat` y `.cmd` se ignoran: pasarían por `cmd.exe`, que es una shell.

- **Office → PDF** elige el conversor por extensión: la CLI de ArtCraft que lee el formato si está instalada (`wordcraft-cli` para `.doc`, `.docx`, `.docm`, `.dotx`, `.odt`, `.rtf`; `gridcraft-cli` para `.xls`, `.xlsx`, `.xlsm`, `.ods`, `.csv`, `.tsv`; `deckcraft-cli` para `.pptx`, `.ppsx`, `.potx`, `.deckcraft`), y LibreOffice para el resto. La herramienta está disponible si hay cualquiera de los dos; un lote con un formato que nadie lee falla antes de convertir nada (`dependency_missing`).
- Si falta un binario, su herramienta aparece desactivada con un texto que explica cómo instalarlo.
- Se invocan siempre con `exec.CommandContext` desde `internal/ext.Invoke` con argumentos separados (nunca a través de una shell), en su propio grupo de procesos (`Setpgid` en Linux, un job object en Windows) y con timeout por herramienta (`GhostscriptTimeout`, `LibreOfficeTimeout`, `ArtCraftTimeout`, `TesseractTimeout`), matando todo el árbol ante cancelación o timeout.

## Decisiones registradas

| Decisión | Alternativas descartadas | Motivo |
|---|---|---|
| Wails + Go | Electron, Tauri, PySide6 | Ligereza, Go ya instalado, pdfcpu nativo |
| pdfcpu | qpdf, MuPDF | Go puro, sin cgo, licencia Apache |
| pdf.js para el render | MuPDF (AGPL, cgo), Poppler | Licencia y cero dependencias nativas |
| Svelte 5 | React, vanilla | Bundle mínimo |
| Ejecución síncrona y cancelable | Jobs async con progreso | Simplicidad; las operaciones largas que nacen en el frontend avanzan página a página. Cada operación lleva un contexto que `app.Cancel()` corta, y cada binario externo tiene su tiempo límite |
| Conversor PDF → Office propio | LibreOffice, UniOffice (licencia comercial), pdf2docx (Python) | Sin dependencias nuevas ni binarios, offline y con el control del resultado |
| OCR de PDF con render de pdf.js | Rasterizado en Go, Ghostscript | pdf.js ya está en la app; no añade dependencias |
| AppImage en releases de GitHub, con update info `gh-releases-zsync` y su `.zsync` | Flatpak, AUR, .deb | Un archivo, cualquier distro. Gear Lever lee la update info incrustada y compara el SHA-1 del `.zsync`; la app no hace llamadas de red, quien consulta GitHub es el gestor de AppImages |
| Instalador NSIS por usuario en Windows, generado por Wails | .exe portable, MSI (WiX) | Crea el acceso en el menú Inicio, se desinstala desde Configuración, no pide administrador e instala WebView2 si falta, algo que un portable no puede hacer sin que la app use la red. Un MSI solo aporta despliegue corporativo y exige otra herramienta |
| Release de Windows sin UPX y con `-webview2 error` | UPX como en Linux; descarga de WebView2 desde la app | Los antivirus marcan los ejecutables comprimidos con UPX y el instalador ya comprime. La app nunca descarga nada: si falta WebView2, lo dice |
| NSIS 3.13 fijado en el CI, con su SHA-256 | El NSIS de la imagen de GitHub | Windows Defender marca como `Bearfoos.A!ml` (falso positivo) el desinstalador que genera NSIS 3.11, y no el de 3.13. Los runners no lo detectan: al cambiar de versión hay que probar `scripts/smoke-installer.ps1` en un Windows con Defender activo |
| `golang.org/x/sys` como dependencia directa (BSD) | `taskkill`, `cmd /c start` | Job objects y `ShellExecute` sin procesos auxiliares ni shell. Ya venía con Wails y pdfcpu |
| Instalador manual (`scripts/install.sh`) | Paquete del sistema, instalación con sudo | Offline, sin root, desinstalable; la versión sale de `git describe` |
