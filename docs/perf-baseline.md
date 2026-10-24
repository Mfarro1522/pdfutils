# Baseline de rendimiento (Fase 0)

Mediciones del esqueleto (sin herramientas activas) sobre el binario de
release, Linux + WebKitGTK. Se miden con `scripts/perf/measure.sh`, que
**falla** si se incumple algún presupuesto.

| Métrica | Meta | Baseline | Estado |
|---|---|---|---|
| Tamaño del binario | < 15 MB | 8,8 MB | ✅ |
| Arranque (lado Go, hasta `OnStartup`) | < 1 s | ~80–150 ms | ✅ |
| RAM en reposo — PSS del árbol de procesos | < 150 MB | ~260 MB | ❌ |
| RAM en reposo — PSS del proceso principal | — | ~117 MB | informativo |

## Notas de medición

- **Arranque:** el script lee el log `startup ready` que emite `main.go`.
  Es el tiempo hasta que Wails llama a `OnStartup` (lado Go listo);
  no incluye el primer pintado del webview.
- **RAM:** se mide el **PSS sumado de todo el árbol de procesos** de la
  app (proceso principal + procesos auxiliares de WebKit:
  `WebKitWebProcess` y `WebKitNetworkProcess`). El proceso principal
  solo consume ~117 MB de PSS; los auxiliares añaden ~140 MB que ningún
  cambio de código puede eliminar: es el suelo de WebKitGTK. Se probó
  `WEBKIT_DISABLE_DMABUF_RENDERER=1` sin efecto (267 MB).
- **Unir 10 PDFs de 10 páginas:** se mide con benchmarks de Go a partir
  de la Fase 1, cuando exista la herramienta `merge`.

## Decisión pendiente

El presupuesto de 150 MB no es alcanzable en Linux con WebKitGTK si se
cuenta el árbol completo. Opciones sobre la mesa:

1. **Subir el presupuesto** a ~300 MB de PSS del árbol (recomendado:
  refleja el suelo real de la plataforma; Tauri en Linux paga lo mismo).
2. Mantener 150 MB pero medir solo el proceso principal (esconde los
  auxiliares; no recomendado).

Hasta que se decida, `scripts/perf/measure.sh` falla por RAM.

## Regresiones

Una regresión que rompa los presupuestos bloquea el merge (ver
`docs/code-quality.md`). El baseline se vuelve a medir al cerrar cada
fase y se actualiza esta tabla.
