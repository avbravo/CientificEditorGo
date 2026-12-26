package server

import (
	"bytes"
	"cientificeditor/internal/ai"
	"cientificeditor/internal/core"
	"cientificeditor/internal/export"
	"cientificeditor/internal/refs"
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

//go:embed web/*
var webFS embed.FS

type WorkspaceState struct {
	Document      core.ScientificDocument    `json:"document"`
	Protocol      core.DoctoralProtocol      `json:"protocol"`
	References    []refs.ReferenceEntry      `json:"references"`
	CitationStyle refs.CitationStyle         `json:"citationStyle"`
	Excalidraw    core.ExcalidrawDocument    `json:"excalidraw"`
	Kanban        core.KanbanBoard           `json:"kanban"`
	Network       refs.CitationNeuralNetwork `json:"network"`
	Suggestions    []core.AcademicSuggestion  `json:"suggestions"`
	Stats          core.DocumentStats         `json:"stats"`
	PdfFolder      string                     `json:"pdfFolder"`
	DefaultSaveDir string                     `json:"defaultSaveDir"`
}

func NewMux() http.Handler {
	mux := http.NewServeMux()
	sub, _ := fs.Sub(webFS, "web")
	mux.Handle("/", http.FileServer(http.FS(sub)))

	mux.HandleFunc("/api/init", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, buildWorkspaceState("slr"))
	})

	mux.HandleFunc("/api/new", func(w http.ResponseWriter, r *http.Request) {
		tpl := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("template")))
		writeJSON(w, buildWorkspaceState(tpl))
	})

	mux.HandleFunc("/api/analyze", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Document   core.ScientificDocument `json:"document"`
			TotalRefs  int                     `json:"totalRefs"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]any{
			"suggestions": core.AnalyzeDocument(&req.Document, req.TotalRefs),
			"stats":       req.Document.ComputeStats(),
		})
	})

	mux.HandleFunc("/api/refs/import", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Format  string `json:"format"` // bib | ris | csv | zotero_json | zotero_api
			Content string `json:"content"`
			UserID  string `json:"userId"`
			APIKey  string `json:"apiKey"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		var (
			imported []refs.ReferenceEntry
			err      error
		)
		switch strings.ToLower(req.Format) {
		case "bib":
			imported = refs.ImportBibTeX(req.Content)
		case "ris":
			imported = refs.ImportRIS(req.Content)
		case "csv":
			imported, err = refs.ImportCSV(req.Content)
		case "zotero_json":
			imported, err = refs.ImportZoteroJSON(req.Content)
		case "zotero_api":
			imported, err = refs.FetchZoteroWebAPI(req.UserID, req.APIKey)
		default:
			http.Error(w, "formato no soportado", http.StatusBadRequest)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]any{"entries": imported})
	})

	mux.HandleFunc("/api/refs/network", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			References []refs.ReferenceEntry `json:"references"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, refs.BuildNeuralNetwork(req.References))
	})

	mux.HandleFunc("/api/export/", func(w http.ResponseWriter, r *http.Request) {
		kind := strings.TrimPrefix(r.URL.Path, "/api/export/")
		var req struct {
			Document      core.ScientificDocument `json:"document"`
			Protocol      core.DoctoralProtocol   `json:"protocol"`
			References    []refs.ReferenceEntry   `json:"references"`
			CitationStyle refs.CitationStyle      `json:"citationStyle"`
			Images        []export.IncomingImage  `json:"images"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		imgMap := export.DecodeIncomingImages(req.Images)
		switch kind {
		case "md":
			bundle, err := export.MarkdownBundleZIP(&req.Document, req.References, req.CitationStyle, &req.Protocol, imgMap)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/zip")
			w.Header().Set("Content-Disposition", `attachment; filename="articulo_cientifico_markdown.zip"`)
			_, _ = w.Write(bundle)
		case "pdf":
			pdf := export.PDFWithImages(&req.Document, req.References, req.CitationStyle, imgMap)
			w.Header().Set("Content-Type", "application/pdf")
			w.Header().Set("Content-Disposition", `attachment; filename="articulo_cientifico.pdf"`)
			_, _ = w.Write(pdf)
		case "docx":
			docx, err := export.DOCXWithImages(&req.Document, req.References, req.CitationStyle, imgMap)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.wordprocessingml.document")
			w.Header().Set("Content-Disposition", `attachment; filename="articulo_cientifico.docx"`)
			_, _ = w.Write(docx)
		default:
			http.Error(w, "formato desconocido", http.StatusNotFound)
		}
	})

	mux.HandleFunc("/api/gemini", func(w http.ResponseWriter, r *http.Request) {
		var req ai.GeminiRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		reply, err := ai.AskGemini(req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]string{"reply": reply})
	})

	// Escanea una carpeta local de Ubuntu buscando archivos PDF de bibliografía
	mux.HandleFunc("/api/pdfs/scan", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Folder string `json:"folder"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		dir := strings.TrimSpace(req.Folder)
		if strings.HasPrefix(dir, "~/") {
			if home, err := os.UserHomeDir(); err == nil {
				dir = filepath.Join(home, dir[2:])
			}
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			http.Error(w, "No se pudo leer la carpeta: "+err.Error(), http.StatusBadRequest)
			return
		}
		var files []string
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".pdf") {
				files = append(files, e.Name())
			}
		}
		sort.Strings(files)
		writeJSON(w, map[string]any{"folder": dir, "files": files})
	})

	// Sirve un PDF de la carpeta configurada para visualizarlo embebido en el visor
	mux.HandleFunc("/api/pdfs/view", func(w http.ResponseWriter, r *http.Request) {
		dir := strings.TrimSpace(r.URL.Query().Get("folder"))
		file := filepath.Base(strings.TrimSpace(r.URL.Query().Get("file")))
		if dir == "" || file == "" || !strings.HasSuffix(strings.ToLower(file), ".pdf") {
			http.Error(w, "Parámetros de PDF inválidos", http.StatusBadRequest)
			return
		}
		if strings.HasPrefix(dir, "~/") {
			if home, err := os.UserHomeDir(); err == nil {
				dir = filepath.Join(home, dir[2:])
			}
		}
		fullPath := filepath.Join(dir, file)
		if _, err := os.Stat(fullPath); err != nil {
			http.Error(w, "Archivo PDF no encontrado", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", `inline; filename="`+file+`"`)
		http.ServeFile(w, r, fullPath)
	})

	// Verifica si un archivo de proyecto ya existe en disco antes de guardar
	mux.HandleFunc("/api/project/check", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Dir      string `json:"dir"`
			Filename string `json:"filename"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		fullPath, err := resolveProjectPath(req.Dir, req.Filename)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		info, err := os.Stat(fullPath)
		if err == nil && !info.IsDir() {
			writeJSON(w, map[string]any{
				"exists":  true,
				"path":    fullPath,
				"size":    info.Size(),
				"modTime": info.ModTime().Format("2006-01-02 15:04:05"),
			})
			return
		}
		writeJSON(w, map[string]any{
			"exists": false,
			"path":   fullPath,
		})
	})

	// Guarda el proyecto (.ce.json) en disco con protección contra sobrescritura accidental
	mux.HandleFunc("/api/project/save", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Dir       string          `json:"dir"`
			Filename  string          `json:"filename"`
			Overwrite bool            `json:"overwrite"`
			Data      json.RawMessage `json:"data"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		fullPath, err := resolveProjectPath(req.Dir, req.Filename)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if info, err := os.Stat(fullPath); err == nil && !info.IsDir() && !req.Overwrite {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusConflict)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"exists":  true,
				"path":    fullPath,
				"size":    info.Size(),
				"modTime": info.ModTime().Format("2006-01-02 15:04:05"),
				"error":   "El archivo ya existe en disco",
			})
			return
		}
		if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
			http.Error(w, "No se pudo crear la carpeta destino: "+err.Error(), http.StatusInternalServerError)
			return
		}
		var pretty bytes.Buffer
		if err := json.Indent(&pretty, req.Data, "", "  "); err != nil {
			pretty.Write(req.Data)
		}
		if err := os.WriteFile(fullPath, pretty.Bytes(), 0o644); err != nil {
			http.Error(w, "No se pudo guardar el archivo: "+err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]any{
			"saved":   true,
			"path":    fullPath,
			"bytes":   pretty.Len(),
			"savedAt": time.Now().Format("2006-01-02 15:04:05"),
		})
	})

	return mux
}

func defaultSaveDir() string {
	if wd, err := os.Getwd(); err == nil && wd != "" {
		return wd
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return home
	}
	return "."
}

func resolveProjectPath(dir, filename string) (string, error) {
	fn := strings.TrimSpace(filename)
	if fn == "" {
		fn = "proyecto_cientifico.ce.json"
	}
	if !strings.HasSuffix(strings.ToLower(fn), ".json") {
		fn += ".ce.json"
	}
	if strings.HasPrefix(fn, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			fn = filepath.Join(home, fn[2:])
		}
	}
	if filepath.IsAbs(fn) {
		return filepath.Clean(fn), nil
	}
	d := strings.TrimSpace(dir)
	if d == "" {
		d = defaultSaveDir()
	}
	if strings.HasPrefix(d, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			d = filepath.Join(home, d[2:])
		}
	}
	return filepath.Clean(filepath.Join(d, filepath.Base(fn))), nil
}

func buildWorkspaceState(template string) WorkspaceState {
	var doc core.ScientificDocument
	if template == "research" {
		doc = core.NewDoctoralResearchTemplate()
	} else {
		doc = core.NewIEEESLRTemplate()
	}
	proto := core.DefaultDoctoralProtocol()
	entries := refs.DefaultSampleReferences()
	return WorkspaceState{
		Document:      doc,
		Protocol:      proto,
		References:    entries,
		CitationStyle: refs.StyleIEEE,
		Excalidraw:    core.DefaultExcalidrawDoc(),
		Kanban:        core.DefaultKanbanBoard(),
		Network:       refs.BuildNeuralNetwork(entries),
		Suggestions:    core.AnalyzeDocument(&doc, len(entries)),
		Stats:          doc.ComputeStats(),
		DefaultSaveDir: defaultSaveDir(),
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}
