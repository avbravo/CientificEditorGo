package export

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
)

// ExportImage contiene una imagen lista para incrustarse en DOCX (PNG), PDF (JPEG) o Markdown (/images).
type ExportImage struct {
	Key      string // ID de figura o clave especial ("slr_diagram", "exclusion_chart", "excalidraw")
	Filename string // ej. "figura1_procedimiento_slr.png"
	PNGBytes []byte
	JPGBytes []byte
	Width    int
	Height   int
}

// IncomingImage es el payload JSON enviado desde el navegador (data URL base64).
type IncomingImage struct {
	Key      string `json:"key"`
	Filename string `json:"filename"`
	DataURL  string `json:"dataUrl"`
}

// DecodeIncomingImages convierte las imágenes base64 enviadas por el frontend en ExportImage listas para DOCX/PDF/MD.
func DecodeIncomingImages(list []IncomingImage) map[string]ExportImage {
	out := make(map[string]ExportImage, len(list))
	for _, item := range list {
		raw, err := decodeDataURL(item.DataURL)
		if err != nil || len(raw) == 0 {
			continue
		}
		if img, ok := buildExportImage(item.Key, item.Filename, raw); ok {
			out[item.Key] = img
		}
	}
	return out
}

// ResolveImage busca la imagen primero en el mapa enviado por el frontend y luego en disco si existe `filePath`.
func ResolveImage(images map[string]ExportImage, key, filePath string) (ExportImage, bool) {
	if images != nil {
		if img, ok := images[key]; ok {
			return img, true
		}
		if img, ok := images[filePath]; ok {
			return img, true
		}
	}
	if filePath != "" {
		if raw, err := os.ReadFile(filePath); err == nil {
			if img, ok := buildExportImage(key, filepath.Base(filePath), raw); ok {
				return img, true
			}
		}
	}
	return ExportImage{}, false
}

func decodeDataURL(dataURL string) ([]byte, error) {
	idx := strings.Index(dataURL, ",")
	if idx < 0 {
		return base64.StdEncoding.DecodeString(strings.TrimSpace(dataURL))
	}
	return base64.StdEncoding.DecodeString(strings.TrimSpace(dataURL[idx+1:]))
}

func buildExportImage(key, filename string, raw []byte) (ExportImage, bool) {
	decoded, format, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return ExportImage{}, false
	}
	bounds := decoded.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 {
		return ExportImage{}, false
	}

	// Asegurar fondo blanco al convertir a JPEG (para PDF /Filter /DCTDecode)
	rgba := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(rgba, rgba.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	draw.Draw(rgba, rgba.Bounds(), decoded, bounds.Min, draw.Over)

	var jpgBuf bytes.Buffer
	if err := jpeg.Encode(&jpgBuf, rgba, &jpeg.Options{Quality: 88}); err != nil {
		return ExportImage{}, false
	}

	safeName := sanitizeFilename(filename)
	if safeName == "" {
		safeName = sanitizeFilename(key) + ".png"
	}
	if !strings.HasSuffix(strings.ToLower(safeName), ".png") && !strings.HasSuffix(strings.ToLower(safeName), ".jpg") && !strings.HasSuffix(strings.ToLower(safeName), ".jpeg") {
		if format == "jpeg" {
			safeName += ".jpg"
		} else {
			safeName += ".png"
		}
	}

	return ExportImage{
		Key:      key,
		Filename: safeName,
		PNGBytes: raw,
		JPGBytes: jpgBuf.Bytes(),
		Width:    w,
		Height:   h,
	}, true
}

func sanitizeFilename(name string) string {
	base := filepath.Base(strings.TrimSpace(name))
	if base == "." || base == "/" || base == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range base {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}
