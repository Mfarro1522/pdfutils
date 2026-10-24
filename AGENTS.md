# AGENTS.md — pdfutils

Clon de iLovePDF como app de escritorio, rápida, ligera y 100 % offline.
**Stack:** Wails (Go + pdfcpu) con Svelte 5 + TS y pdf.js en el frontend.

## Antes de tocar código, lee

- [`PLAN.md`](PLAN.md): objetivo, decisiones y fases. Trabaja dentro de la fase actual.
- [`docs/architecture.md`](docs/architecture.md): capas, estructura de carpetas, contrato `Tool` y flujo de una operación.
- [`docs/code-quality.md`](docs/code-quality.md): reglas de Go/TS, tests (≥ 80 % en `internal/`), CI y presupuestos de rendimiento.
- [`docs/design.md`](docs/design.md): navegación, design tokens, accesibilidad, i18n y archivos de salida.

## Reglas que no se negocian

- Nada de llamadas de red ni telemetría.
- `pdfcpu` solo se importa en `internal/pdf`. Los binarios externos solo se invocan desde `internal/ext`, con `exec.Command` y sin shell.
- Nunca sobrescribir archivos del usuario.
- Código y comentarios en inglés; docs en español; textos de UI siempre vía i18n.
- Estilos solo con tokens de `frontend/src/styles/tokens.css`.
- Nada de dependencias GPL/AGPL. Cada dependencia nueva se justifica.
- Si un cambio contradice un doc de `docs/`, actualiza el doc en el mismo cambio.
