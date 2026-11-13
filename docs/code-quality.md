# Criterios de calidad de código

## Generales

- **Idioma:** identificadores, comentarios y mensajes de commit en inglés. Los docs van en español y los textos de UI en los archivos de i18n.
- **Commits:** Conventional Commits (`feat:`, `fix:`, `refactor:`, `test:`, `docs:`, `chore:`).
- **Sin red:** ningún paquete puede abrir conexiones de red. Una dependencia nueva que lo haga se rechaza.
- **Dependencias mínimas:** cada dependencia nueva se justifica en el PR. Se prefiere la stdlib.
- **Licencias compatibles con MIT:** se aceptan MIT, BSD y Apache 2.0, y SIL OFL 1.1 solo para fuentes. GPL y AGPL están prohibidas en el binario.
- **Fuentes incluidas:** dos, ambas OFL 1.1 y con su licencia en `frontend/public/licenses/`: Press Start 2P (unos 12,5 KB) para el tema Arcade —ninguna fuente de píxeles viene instalada de serie— y Patrick Hand (unos 24 KB) para el tema Papel.

## Go

- Formato con `gofmt`/`goimports`. Lint con `golangci-lint` (como mínimo `govet`, `errcheck`, `staticcheck`, `revive`).
- Los errores se envuelven con contexto: `fmt.Errorf("merge: %w", err)`. Nada de `panic` fuera de `main`.
- `pdfcpu` solo se importa en `internal/pdf`. Los binarios externos solo se invocan desde `internal/ext`.
- Los binarios externos se llaman con `exec.Command(bin, args...)`, nunca con `sh -c`. Las rutas del usuario se tratan como no confiables.
- Funciones cortas y nombres claros. Comentarios solo donde el *porqué* no sea obvio.
- Toda herramienta implementa `tools.Tool` y se registra en el `Registry`.

## Frontend (Svelte 5 + TS)

- TypeScript en modo `strict`. Nada de `any` sin un comentario que lo justifique.
- Lint con ESLint y formato con Prettier. `svelte-check` sin errores.
- Componentes pequeños y con runes (`$state`, `$derived`, `$props`).
- Ningún texto visible hardcodeado: todo pasa por `lib/i18n` (es/en).
- Los estilos usan tokens de `styles/tokens.css`. No se permiten colores ni espaciados literales en los componentes.
- pdf.js se carga en un web worker y las miniaturas se renderizan de forma perezosa (solo las visibles).

## Tests

| Capa | Exigencia |
|---|---|
| `internal/` (Go) | Cobertura ≥ 80 %. Tests por herramienta con PDFs de `testdata/` |
| Frontend | Tests (Vitest) de componentes clave: DropZone, Thumbnails, lógica de opciones |
| e2e | Smoke básico por herramienta del MVP: cargar archivo → ejecutar → archivo de salida válido |

- Los tests de Go verifican que la salida sea un PDF válido (`pdfcpu validate`) y que tenga el número de páginas esperado.
- Todo bug corregido lleva un test que lo reproduce.

## CI (obligatorio para mergear)

1. `gofmt -l` vacío + `golangci-lint run`
2. `go test ./... -cover` (≥ 80 % en `internal/`)
3. `npm run check && npm run lint && npm test` en `frontend/`
4. Build de Wails y comprobación del tamaño del binario (< 15 MB)

## Presupuestos de rendimiento

Una regresión que los rompa bloquea el merge.

| Métrica | Meta |
|---|---|
| Arranque en frío | < 1 s |
| Tamaño del binario | < 15 MB |
| RAM en reposo (PSS del árbol de procesos) | < 350 MB |
| Unir 10 PDFs de 10 páginas | < 2 s |

Se miden con benchmarks de Go (`go test -bench`) para las operaciones y con `scripts/perf/measure.sh` para el arranque y la RAM. La RAM se mide en PSS (`smaps_rollup`): WebKitGTK mapea ~140 MB de librerías compartidas que el RSS contabiliza enteras. El baseline actual vive en [`perf-baseline.md`](perf-baseline.md).
