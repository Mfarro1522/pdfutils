# Baseline de rendimiento

Mediciones sobre el binario de release, Linux + WebKitGTK. Se miden con
`scripts/perf/measure.sh`, que **falla** si se incumple algún
presupuesto. El baseline se vuelve a medir al cerrar cada fase.

| Métrica | Meta | Fase 0 | Fase 1–3 (14 herramientas) | Fase 4 (15 herramientas) | Estado |
|---|---|---|---|---|---|
| Tamaño del binario | < 15 MB | 8,8 MB | 6,9 MB (UPX) | 7,1 MB (UPX) | ✅ |
| Arranque (lado Go, hasta `OnStartup`) | < 1 s | ~150 ms | ~85 ms | ~100 ms | ✅ |
| RAM en reposo — PSS del árbol de procesos | < 350 MB | ~260 MB | ~290 MB | ~318 MB | ✅ |
| Unir 10 PDFs de 10 páginas | < 2 s | — | **5,8 ms** | **5,0 ms** | ✅ |

El binario sin UPX pesa ~18 MB (pdfcpu es la mayor parte); el script de
release lo comprime con `upx --best`. Sin UPX el chequeo de tamaño falla
con un aviso claro.

## Windows

Medido a mano en Windows 11 con WebView2 (`measure.sh` es solo para Linux):

| Métrica | Valor |
|---|---|
| Instalador | 9,3 MB (el CI falla si pasa de 15 MB) |
| Ejecutable instalado, sin UPX | 19,8 MB |
| Arranque (lado Go, hasta `OnStartup`) | ~220 ms; ~750 ms la primera vez |

La RAM en reposo no se ha medido en Windows.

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

## PDF → Office (sin presupuesto propio)

Medido en la app real con WebKitGTK sin pantalla (broadway), desde que se
pulsa el botón hasta el resultado:

| Documento | Word | PowerPoint |
|---|---|---|
| 40 páginas, sobre todo texto y dibujos vectoriales | 2,8 s | 3,4 s |
| 42 páginas, con fotos | 2,9 s | 3,3 s |

## Regresiones

Una regresión que rompa los presupuestos bloquea el merge (ver
`docs/code-quality.md`).
