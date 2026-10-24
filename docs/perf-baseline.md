# Baseline de rendimiento

Mediciones sobre el binario de release, Linux + WebKitGTK. Se miden con
`scripts/perf/measure.sh`, que **falla** si se incumple algún
presupuesto. El baseline se vuelve a medir al cerrar cada fase.

| Métrica | Meta | Fase 0 | Fase 1–3 (14 herramientas) | Estado |
|---|---|---|---|---|
| Tamaño del binario | < 15 MB | 8,8 MB | 6,9 MB (UPX) | ✅ |
| Arranque (lado Go, hasta `OnStartup`) | < 1 s | ~150 ms | ~85 ms | ✅ |
| RAM en reposo — PSS del árbol de procesos | < 350 MB | ~260 MB | ~290 MB | ✅ |
| Unir 10 PDFs de 10 páginas | < 2 s | — | **5,8 ms** | ✅ |

El binario sin UPX pesa ~18 MB (pdfcpu es la mayor parte); el script de
release lo comprime con `upx --best`. Sin UPX el chequeo de tamaño falla
con un aviso claro.

## Notas de medición

- **Arranque:** el script lee el log `startup ready` que emite `main.go`.
  Es el tiempo hasta que Wails llama a `OnStartup` (lado Go listo); no
  incluye el primer pintado del webview.
- **Merge:** `go test ./internal/tools/merge -bench . -benchtime 10x`
  (340× por debajo del presupuesto).
- **RAM:** se mide el **PSS sumado de todo el árbol de procesos** (main
  + `WebKitWebProcess` + `WebKitNetworkProcess`). El presupuesto es
  350 MB: ~120 MB del proceso principal + el suelo de WebKitGTK en los
  procesos auxiliares (~170 MB que ningún cambio de código puede
  eliminar; Tauri paga lo mismo en Linux). El límite original de
  150 MB se descartó por inalcanzable midiendo el árbol completo.

## Regresiones

Una regresión que rompa los presupuestos bloquea el merge (ver
`docs/code-quality.md`).
