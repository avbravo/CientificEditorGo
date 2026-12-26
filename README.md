# 🔬 CientificEditor (Go)

Migración completa a **Go (100% biblioteca estándar, cero dependencias CGo)** del procesador de palabras científico **`CientificEditor`**, con **menú lateral colapsable moderno**, **temas Oscuro / Claro / Sistema** y **Zoom interactivo en toda la interfaz y en los lienzos gráficos**.

## Novedades clave en la versión Go

- **Menú atractivo y moderno**: barra lateral colapsable (`☰`) con indicadores visuales por módulo y barra superior con acciones rápidas de guardado/exportación.
- **Zoom completo en todas las interfaces**:
  - **Zoom global de la UI (`70% – 180%`)** con botones `−` / `+` / `↺`, control deslizante y atajos `Ctrl +`, `Ctrl -`, `Ctrl 0`.
  - **Zoom interactivo independiente** en el **Diagrama PRISMA 2020**, la **Red Neuronal de Artículos** (rueda del mouse + arrastrar fondo + arrastrar nodos) y el **Lienzo Excalidraw** (rueda del mouse + arrastrar bloques).
- **Módulos completos**:
  - **Editor Científico**: plantilla IEEE Access SLR, tablas editables, figuras, viñetas, citas en línea, búsqueda/reemplazo en texto completo y revisor académico con correcciones en 1 clic.
  - **Protocolo Doctoral**: SLR/LSR (Kitchenham), SMS (Petersen), PRISMA 2020, PICOC, RQ, 7 bases de datos, criterios `E1..E4`, diagrama PRISMA SVG, checklist `QA1..QA8` y **Kappa de Cohen (κ)**.
  - **Referencias y Zotero**: formatos **IEEE, APA 7, Vancouver, Chicago, ACM, Springer LNCS**; importación de **`.bib`, `.ris`, `.csv`, Zotero JSON** y **Zotero Web API**.
  - **Red Neuronal de Citas** + **Diagramas Excalidraw (`.excalidraw` v2)** + **Tablero Kanban** + **Asistente Google Gemini**.
  - **Exportación nativa en Go puro**: **Markdown (`.md`)**, **PDF (`.pdf`)** y **Word (`.docx`)**.

## Cómo compilar y ejecutar

```bash
cd /home/avbravo/rustprojects/CientificEditorGo

# Ejecutar pruebas unitarias
go test ./...

# Compilar binario único autónomo
go build -o CientificEditor ./cmd/CientificEditor

# Ejecutar (abre ventana de escritorio automáticamente)
export GEMINI_API_KEY="tu_api_key_opcional"
./CientificEditor
```

Si prefieres abrirlo manualmente en tu navegador en un puerto específico:

```bash
./CientificEditor --port 8787 --no-browser
```
