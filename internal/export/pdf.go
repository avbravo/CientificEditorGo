package export

import (
	"bytes"
	"cientificeditor/internal/core"
	"cientificeditor/internal/refs"
	"fmt"
	"strings"
)

type pdfBlock struct {
	isImage bool
	text    string
	font    string
	size    int
	spacing int
	// Campos de imagen si isImage == true
	imgIndex int // índice 1-based en pdfImages
	drawW    float64
	drawH    float64
}

type pdfImageObj struct {
	name   string
	jpg    []byte
	width  int
	height int
}

// PDF genera un PDF 1.4 multipágina sin imágenes adicionales.
func PDF(doc *core.ScientificDocument, entries []refs.ReferenceEntry, style refs.CitationStyle) []byte {
	return PDFWithImages(doc, entries, style, nil)
}

// PDFWithImages genera un PDF 1.4 multipágina válido con todas las imágenes embebidas como XObjects JPEG.
func PDFWithImages(doc *core.ScientificDocument, entries []refs.ReferenceEntry, style refs.CitationStyle, images map[string]ExportImage) []byte {
	var blocks []pdfBlock
	var pdfImages []pdfImageObj

	for _, l := range wrapText(doc.Title, 62) {
		blocks = append(blocks, pdfBlock{text: l, font: "F2", size: 16, spacing: 20})
	}
	blocks = append(blocks, pdfBlock{text: fmt.Sprintf("%s | DOI: %s", doc.Journal, doc.DOI), font: "F1", size: 9, spacing: 14})

	if len(doc.Authors) > 0 {
		var auths []string
		for _, a := range doc.Authors {
			auths = append(auths, fmt.Sprintf("%s (%s)", a.Name, a.Affiliation))
		}
		for _, l := range wrapText(strings.Join(auths, "; "), 88) {
			blocks = append(blocks, pdfBlock{text: l, font: "F1", size: 9, spacing: 13})
		}
	}

	addH := func(t string) {
		blocks = append(blocks, pdfBlock{text: "", font: "F1", size: 8, spacing: 8})
		for _, l := range wrapText(t, 74) {
			blocks = append(blocks, pdfBlock{text: l, font: "F2", size: 12, spacing: 16})
		}
	}
	addP := func(t string) {
		for _, l := range wrapText(t, 88) {
			blocks = append(blocks, pdfBlock{text: l, font: "F1", size: 10, spacing: 14})
		}
	}
	addImg := func(img ExportImage, caption string) {
		if len(img.JPGBytes) == 0 || img.Width <= 0 || img.Height <= 0 {
			addP(caption)
			return
		}
		idx := len(pdfImages) + 1
		pdfImages = append(pdfImages, pdfImageObj{
			name:   fmt.Sprintf("Im%d", idx),
			jpg:    img.JPGBytes,
			width:  img.Width,
			height: img.Height,
		})
		const maxW = 490.0
		const maxH = 340.0
		drawW := maxW
		drawH := maxW * (float64(img.Height) / float64(img.Width))
		if drawH > maxH {
			drawH = maxH
			drawW = maxH * (float64(img.Width) / float64(img.Height))
		}
		blocks = append(blocks, pdfBlock{
			isImage:  true,
			imgIndex: idx,
			drawW:    drawW,
			drawH:    drawH,
		})
		for _, l := range wrapText(caption, 86) {
			blocks = append(blocks, pdfBlock{text: l, font: "F2", size: 9, spacing: 13})
		}
	}
	addFigure := func(fig core.FigureBlock) {
		lookupKey := fig.ID
		if fig.IsSLRDiagram {
			lookupKey = "slr_diagram"
		} else if fig.IsExcalidraw {
			lookupKey = "excalidraw"
		}
		if img, ok := ResolveImage(images, lookupKey, fig.FilePath); ok {
			addImg(img, fig.Caption)
		} else {
			addP(fmt.Sprintf("%s (%s)", fig.Caption, fig.FilePath))
		}
	}
	addTbl := func(tbl core.TableBlock) {
		addH(tbl.Caption)
		if len(tbl.Headers) > 0 {
			addP(strings.Join(tbl.Headers, " | "))
		}
		for _, row := range tbl.Rows {
			addP(strings.Join(row, " | "))
		}
	}

	addH("RESUMEN")
	addP(doc.AbstractText)
	if len(doc.Keywords) > 0 {
		addP("TERMINOS DEL INDICE: " + strings.Join(doc.Keywords, ", "))
	}

	for _, sec := range doc.Sections {
		addH(fmt.Sprintf("%s. %s", sec.Code, sec.Title))
		for _, p := range strings.Split(sec.Body, "\n") {
			c := strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(p), "#"))
			if c != "" {
				addP(c)
			}
		}
		for _, tbl := range sec.Tables {
			addTbl(tbl)
		}
		for _, fig := range sec.Figures {
			addFigure(fig)
		}
		for _, sub := range sec.SubSections {
			addH(fmt.Sprintf("%s %s", sub.Code, sub.Title))
			for _, p := range strings.Split(sub.Body, "\n") {
				c := strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(p), "#"))
				if c != "" {
					addP(c)
				}
			}
			if sub.SearchStrategy != nil {
				if sub.SearchStrategy.Mode == "per_rq" {
					addH("Cadenas de busqueda por pregunta de investigacion")
					for _, r := range sub.SearchStrategy.PerRQRows {
						addP(fmt.Sprintf("%s (%s): %s", r.RQCode, r.Database, r.Query))
					}
				} else if strings.TrimSpace(sub.SearchStrategy.MasterQuery) != "" {
					addP("Cadena de busqueda maestra: " + sub.SearchStrategy.MasterQuery)
				}
			}
			if sub.ExclusionDesign != nil {
				if img, ok := ResolveImage(images, "exclusion_chart", ""); ok {
					addImg(img, sub.ExclusionDesign.Title)
				}
			}
			if sub.SLRExecutionSummary != nil {
				if img, ok := ResolveImage(images, "slr_exec_summary", ""); ok {
					addImg(img, sub.SLRExecutionSummary.Title)
				}
			}
			if sub.ChartBlock != nil {
				if img, ok := ResolveImage(images, "chart_"+sub.ID, ""); ok {
					addImg(img, sub.ChartBlock.Title)
				}
			}
			for _, tbl := range sub.Tables {
				addTbl(tbl)
			}
			for _, fig := range sub.Figures {
				addFigure(fig)
			}
		}
	}

	addH(fmt.Sprintf("REFERENCIAS (%s)", style))
	for i, r := range entries {
		addP(r.FormatBibliography(i+1, style))
	}

	// Paginación A4 (595 x 842 pt)
	var pages []string
	var cur strings.Builder
	y := 790.0
	for _, blk := range blocks {
		if blk.isImage {
			needed := blk.drawH + 14.0
			if y-needed < 55.0 {
				pages = append(pages, cur.String())
				cur.Reset()
				y = 790.0
			}
			imgY := y - blk.drawH
			imgX := 50.0 + (495.0-blk.drawW)*0.5
			fmt.Fprintf(&cur, "q %.2f 0 0 %.2f %.2f %.2f cm /Im%d Do Q\n", blk.drawW, blk.drawH, imgX, imgY, blk.imgIndex)
			y = imgY - 12.0
		} else {
			if y-float64(blk.spacing) < 55.0 {
				pages = append(pages, cur.String())
				cur.Reset()
				y = 790.0
			}
			fmt.Fprintf(&cur, "BT /%s %d Tf 50 %.1f Td (%s) Tj ET\n", blk.font, blk.size, y, pdfEscape(blk.text))
			y -= float64(blk.spacing)
		}
	}
	if cur.Len() > 0 || len(pages) == 0 {
		pages = append(pages, cur.String())
	}

	// Ensamblaje de objetos PDF 1.4
	// 1: Catalog, 2: Pages, 3: F1, 4: F2
	// 5..5+len(pdfImages)-1: Image XObjects
	// Siguientes pares: Page + Content stream
	var pdf bytes.Buffer
	pdf.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	offsets := []int{0}
	writeObjBytes := func(id int, content []byte) {
		for len(offsets) <= id {
			offsets = append(offsets, 0)
		}
		offsets[id] = pdf.Len()
		fmt.Fprintf(&pdf, "%d 0 obj\n", id)
		pdf.Write(content)
		pdf.WriteString("\nendobj\n")
	}

	imgBaseID := 5
	pageBaseID := imgBaseID + len(pdfImages)

	var xobjEntries []string
	for i, im := range pdfImages {
		xobjEntries = append(xobjEntries, fmt.Sprintf("/%s %d 0 R", im.name, imgBaseID+i))
	}
	xobjDict := ""
	if len(xobjEntries) > 0 {
		xobjDict = fmt.Sprintf(" /XObject << %s >>", strings.Join(xobjEntries, " "))
	}

	var kids []string
	for i := range pages {
		kids = append(kids, fmt.Sprintf("%d 0 R", pageBaseID+i*2))
	}

	writeObjBytes(1, []byte("<< /Type /Catalog /Pages 2 0 R >>"))
	writeObjBytes(2, []byte(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(pages))))
	writeObjBytes(3, []byte("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>"))
	writeObjBytes(4, []byte("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>"))

	for i, im := range pdfImages {
		var obj bytes.Buffer
		fmt.Fprintf(&obj, "<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode /Length %d >>\nstream\n",
			im.width, im.height, len(im.jpg))
		obj.Write(im.jpg)
		obj.WriteString("\nendstream")
		writeObjBytes(imgBaseID+i, obj.Bytes())
	}

	for i, stream := range pages {
		pID := pageBaseID + i*2
		cID := pID + 1
		writeObjBytes(pID, []byte(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 3 0 R /F2 4 0 R >>%s >> /Contents %d 0 R >>", xobjDict, cID)))
		writeObjBytes(cID, []byte(fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", len(stream), stream)))
	}

	xref := pdf.Len()
	fmt.Fprintf(&pdf, "xref\n0 %d\n0000000000 65535 f \n", len(offsets))
	for _, off := range offsets[1:] {
		fmt.Fprintf(&pdf, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&pdf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets), xref)
	return pdf.Bytes()
}

func wrapText(s string, maxChars int) []string {
	var out []string
	var cur strings.Builder
	for _, w := range strings.Fields(s) {
		if cur.Len()+len(w)+1 > maxChars && cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
		}
		if cur.Len() > 0 {
			cur.WriteByte(' ')
		}
		cur.WriteString(w)
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

func pdfEscape(s string) string {
	var b strings.Builder
	for _, ch := range s {
		switch {
		case ch == '(':
			b.WriteString(`\(`)
		case ch == ')':
			b.WriteString(`\)`)
		case ch == '\\':
			b.WriteString(`\\`)
		case ch >= 32 && ch <= 126:
			b.WriteRune(ch)
		case ch >= 160 && ch <= 255:
			fmt.Fprintf(&b, "\\%03o", ch)
		case ch == '–' || ch == '—':
			b.WriteByte('-')
		case ch == '“' || ch == '”':
			b.WriteByte('"')
		case ch == '‘' || ch == '’':
			b.WriteByte('\'')
		default:
			b.WriteByte(' ')
		}
	}
	return b.String()
}
