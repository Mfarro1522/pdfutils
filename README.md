# pdfutils

Clon de iLovePDF como app de escritorio: rápida, ligera y **100 % offline**.
Sin servidor, sin cuentas y sin telemetría — tus archivos nunca salen de tu
equipo.

## Stack

- [Wails v2](https://wails.io) (Go + webview del sistema)
- [pdfcpu](https://github.com/pdfcpu/pdfcpu) como motor PDF (Apache 2.0)
- Svelte 5 + TypeScript + Vite en el frontend, con pdf.js para miniaturas

## Desarrollo

Requisitos: Go 1.25+, Node 22+, y en Linux `libgtk-3-dev` +
`libwebkit2gtk-4.1-dev`.

```sh
wails dev                      # app con hot reload
wails build -tags webkit2_41   # binario de release (build/bin/pdfutils)
go test ./...                  # tests de Go
cd frontend && npm test        # tests del frontend
```

El tag `webkit2_41` selecciona WebKitGTK 4.1 (Wails busca 4.0 por defecto).

## Instalación manual (offline)

```sh
scripts/install.sh            # compila si hace falta e instala en ~/.local
scripts/install.sh --build    # fuerza una compilación nueva antes de instalar
scripts/uninstall.sh          # quita solo lo que instaló install.sh
```

Instala el binario en `~/.local/bin`, el icono y la versión en
`~/.local/share/pdfutils/` y la entrada de menú en
`~/.local/share/applications/`. No usa sudo ni red. Volver a ejecutar
`install.sh` actualiza la instalación. Usa `PREFIX=/otra/ruta` para cambiar
el destino. La versión es la de `git describe` (crea un tag `vX.Y.Z` para
versionar).

## Documentación

- [`PLAN.md`](PLAN.md) — objetivo, decisiones y fases
- [`docs/architecture.md`](docs/architecture.md) — capas y contrato `Tool`
- [`docs/code-quality.md`](docs/code-quality.md) — reglas de código y CI
- [`docs/design.md`](docs/design.md) — navegación, tokens y accesibilidad
- [`docs/perf-baseline.md`](docs/perf-baseline.md) — presupuestos de rendimiento
