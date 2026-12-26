package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestProjectCheckAndSaveOverwriteFlow(t *testing.T) {
	mux := NewMux()
	tmpDir := t.TempDir()
	filename := "mi_articulo.ce.json"

	// 1. Verificar antes de guardar -> no existe
	checkBody, _ := json.Marshal(map[string]any{"dir": tmpDir, "filename": filename})
	req := httptest.NewRequest(http.MethodPost, "/api/project/check", bytes.NewReader(checkBody))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("esperado 200 en check, obtenido %d", rec.Code)
	}
	var checkRes map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &checkRes)
	if checkRes["exists"] != false {
		t.Fatalf("esperado exists=false, obtenido %v", checkRes["exists"])
	}

	// 2. Primer guardado (overwrite=false) -> 200 OK
	saveBody1, _ := json.Marshal(map[string]any{
		"dir":       tmpDir,
		"filename":  filename,
		"overwrite": false,
		"data":      map[string]string{"version": "v1"},
	})
	req = httptest.NewRequest(http.MethodPost, "/api/project/save", bytes.NewReader(saveBody1))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("esperado 200 en primer save, obtenido %d: %s", rec.Code, rec.Body.String())
	}

	// 3. Verificar de nuevo -> ahora existe
	req = httptest.NewRequest(http.MethodPost, "/api/project/check", bytes.NewReader(checkBody))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	_ = json.Unmarshal(rec.Body.Bytes(), &checkRes)
	if checkRes["exists"] != true {
		t.Fatalf("esperado exists=true tras guardar, obtenido %v", checkRes["exists"])
	}

	// 4. Segundo guardado sin confirmar sobrescritura (overwrite=false) -> 409 Conflict
	saveBody2, _ := json.Marshal(map[string]any{
		"dir":       tmpDir,
		"filename":  filename,
		"overwrite": false,
		"data":      map[string]string{"version": "v2"},
	})
	req = httptest.NewRequest(http.MethodPost, "/api/project/save", bytes.NewReader(saveBody2))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("esperado 409 Conflict sin overwrite, obtenido %d", rec.Code)
	}
	raw, _ := os.ReadFile(filepath.Join(tmpDir, filename))
	if !bytes.Contains(raw, []byte(`"v1"`)) {
		t.Fatalf("el archivo no debió sobrescribirse sin confirmación: %s", string(raw))
	}

	// 5. Segundo guardado confirmando sobrescritura (overwrite=true) -> 200 OK
	saveBody3, _ := json.Marshal(map[string]any{
		"dir":       tmpDir,
		"filename":  filename,
		"overwrite": true,
		"data":      map[string]string{"version": "v2"},
	})
	req = httptest.NewRequest(http.MethodPost, "/api/project/save", bytes.NewReader(saveBody3))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("esperado 200 con overwrite=true, obtenido %d", rec.Code)
	}
	raw, _ = os.ReadFile(filepath.Join(tmpDir, filename))
	if !bytes.Contains(raw, []byte(`"v2"`)) {
		t.Fatalf("el archivo debió actualizarse a v2: %s", string(raw))
	}
}
