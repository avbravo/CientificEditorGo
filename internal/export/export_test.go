package export

import (
	"archive/zip"
	"bytes"
	"cientificeditor/internal/core"
	"cientificeditor/internal/refs"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
)

func makeTinyTestPNGDataURL() string {
	img := image.NewRGBA(image.Rect(0, 0, 16, 12))
	for y := 0; y < 12; y++ {
		for x := 0; x < 16; x++ {
			img.Set(x, y, color.RGBA{37, 99, 235, 255})
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

func TestExportsMarkdownPDFDOCXWithImages(t *testing.T) {
	doc := core.NewIEEESLRTemplate()
	entries := refs.DefaultSampleReferences()
	proto := core.DefaultDoctoralProtocol()

	dataURL := makeTinyTestPNGDataURL()
	imgMap := DecodeIncomingImages([]IncomingImage{
		{Key: "slr_diagram", Filename: "figura1_slr.png", DataURL: dataURL},
		{Key: "exclusion_chart", Filename: "figura2_exclusiones.png", DataURL: dataURL},
	})

	// 1. Markdown ZIP con carpeta images/ y enlaces images/...
	mdZip, err := MarkdownBundleZIP(&doc, entries, refs.StyleIEEE, &proto, imgMap)
	if err != nil {
		t.Fatalf("MarkdownBundleZIP failed: %v", err)
	}
	zr, err := zip.NewReader(bytes.NewReader(mdZip), int64(len(mdZip)))
	if err != nil {
		t.Fatalf("invalid markdown zip: %v", err)
	}
	foundMD, foundImg1, foundImg2 := false, false, false
	for _, f := range zr.File {
		switch f.Name {
		case "articulo_cientifico.md":
			foundMD = true
		case "images/figura1_slr.png":
			foundImg1 = true
		case "images/figura2_exclusiones.png":
			foundImg2 = true
		}
	}
	if !foundMD || !foundImg1 || !foundImg2 {
		t.Fatalf("expected markdown + images/ folder entries, got md=%v img1=%v img2=%v", foundMD, foundImg1, foundImg2)
	}

	// 2. PDF con XObjects JPEG embebidos
	pdf := PDFWithImages(&doc, entries, refs.StyleAPA7, imgMap)
	if !bytes.HasPrefix(pdf, []byte("%PDF-1.4")) || !bytes.Contains(pdf, []byte("/Subtype /Image")) {
		t.Fatalf("expected valid PDF with embedded /Subtype /Image XObjects")
	}

	// 3. DOCX con word/media/image1.png
	docx, err := DOCXWithImages(&doc, entries, refs.StyleIEEE, imgMap)
	if err != nil {
		t.Fatalf("DOCXWithImages failed: %v", err)
	}
	dzr, err := zip.NewReader(bytes.NewReader(docx), int64(len(docx)))
	if err != nil {
		t.Fatalf("invalid docx zip: %v", err)
	}
	hasMedia := false
	for _, f := range dzr.File {
		if strings.HasPrefix(f.Name, "word/media/image") {
			hasMedia = true
		}
	}
	if !hasMedia {
		t.Fatalf("expected embedded image in word/media/")
	}
}
