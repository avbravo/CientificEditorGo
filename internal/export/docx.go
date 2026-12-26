package export

import (
	"archive/zip"
	"bytes"
	"cientificeditor/internal/core"
	"cientificeditor/internal/refs"
	"fmt"
	"strings"
)

type docxMedia struct {
	relID    string
	zipPath  string
	target   string
	filename string
	bytes    []byte
	cxEMU    int64
	cyEMU    int64
	docPrID  int
}

// DOCX genera un archivo Word (.docx OOXML) sin imágenes adicionales.
func DOCX(doc *core.ScientificDocument, entries []refs.ReferenceEntry, style refs.CitationStyle) ([]byte, error) {
	return DOCXWithImages(doc, entries, style, nil)
}

// DOCXWithImages genera un archivo Word (.docx OOXML) válido con imágenes PNG embebidas en `word/media/`.
func DOCXWithImages(doc *core.ScientificDocument, entries []refs.ReferenceEntry, style refs.CitationStyle, images map[string]ExportImage) ([]byte, error) {
	var mediaList []docxMedia
	docXML := buildDocumentXML(doc, entries, style, images, &mediaList)

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	files := map[string]string{
		"[Content_Types].xml":          contentTypesXML,
		"_rels/.rels":                  relsXML,
		"word/_rels/document.xml.rels": buildDocRelsXML(mediaList),
		"word/styles.xml":              stylesXML,
		"word/document.xml":            docXML,
	}

	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(body)); err != nil {
			return nil, err
		}
	}

	for _, m := range mediaList {
		w, err := zw.Create(m.zipPath)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(m.bytes); err != nil {
			return nil, err
		}
	}

	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func xmlEsc(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;")
	return r.Replace(s)
}

func pXML(text, styleID string, bold bool) string {
	ppr := ""
	if styleID != "" {
		ppr = fmt.Sprintf(`<w:pPr><w:pStyle w:val="%s"/></w:pPr>`, styleID)
	}
	rpr := ""
	if bold {
		rpr = `<w:rPr><w:b/></w:rPr>`
	}
	return fmt.Sprintf(`<w:p>%s<w:r>%s<w:t xml:space="preserve">%s</w:t></w:r></w:p>`, ppr, rpr, xmlEsc(text))
}

func drawingParagraphXML(m docxMedia) string {
	return fmt.Sprintf(`<w:p><w:pPr><w:jc w:val="center"/></w:pPr><w:r><w:drawing><wp:inline distT="0" distB="0" distL="0" distR="0" xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing"><wp:extent cx="%d" cy="%d"/><wp:docPr id="%d" name="%s"/><a:graphic xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:pic xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:nvPicPr><pic:cNvPr id="%d" name="%s"/><pic:cNvPicPr/></pic:nvPicPr><pic:blipFill><a:blip r:embed="%s" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill><pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="%d" cy="%d"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr></pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r></w:p>`,
		m.cxEMU, m.cyEMU, m.docPrID, xmlEsc(m.filename), m.docPrID, xmlEsc(m.filename), m.relID, m.cxEMU, m.cyEMU)
}

func buildDocumentXML(
	doc *core.ScientificDocument,
	entries []refs.ReferenceEntry,
	style refs.CitationStyle,
	images map[string]ExportImage,
	mediaList *[]docxMedia,
) string {
	var b strings.Builder
	b.WriteString(pXML(doc.Title, "Title", true))

	var auths []string
	for _, a := range doc.Authors {
		auths = append(auths, fmt.Sprintf("%s (%s)", a.Name, a.Affiliation))
	}
	if len(auths) > 0 {
		b.WriteString(pXML(strings.Join(auths, "; "), "", false))
	}

	b.WriteString(pXML("RESUMEN", "Heading1", true))
	b.WriteString(pXML(doc.AbstractText, "", false))
	if len(doc.Keywords) > 0 {
		b.WriteString(pXML("TÉRMINOS DEL ÍNDICE: "+strings.Join(doc.Keywords, ", "), "", true))
	}

	embedImg := func(img ExportImage, caption string) {
		idx := len(*mediaList) + 1
		// Ajustar a un ancho máximo de 5.8 pulgadas (5303520 EMU) conservando proporción
		const maxCX int64 = 5303520
		cx := maxCX
		cy := int64(float64(maxCX) * (float64(img.Height) / float64(max(1, img.Width))))
		if cy > 6400000 {
			cy = 6400000
			cx = int64(float64(cy) * (float64(img.Width) / float64(max(1, img.Height))))
		}
		target := fmt.Sprintf("media/image%d.png", idx)
		m := docxMedia{
			relID:    fmt.Sprintf("rIdImg%d", idx),
			zipPath:  "word/" + target,
			target:   target,
			filename: img.Filename,
			bytes:    img.PNGBytes,
			cxEMU:    cx,
			cyEMU:    cy,
			docPrID:  idx,
		}
		*mediaList = append(*mediaList, m)
		b.WriteString(drawingParagraphXML(m))
		b.WriteString(pXML(caption, "", true))
	}

	writeFigure := func(fig core.FigureBlock) {
		lookupKey := fig.ID
		if fig.IsSLRDiagram {
			lookupKey = "slr_diagram"
		} else if fig.IsExcalidraw {
			lookupKey = "excalidraw"
		}
		if img, ok := ResolveImage(images, lookupKey, fig.FilePath); ok {
			embedImg(img, fig.Caption)
		} else {
			b.WriteString(pXML(fmt.Sprintf("%s [%s]", fig.Caption, fig.FilePath), "", true))
		}
	}

	writeTbl := func(tbl core.TableBlock) {
		b.WriteString(pXML(tbl.Caption, "", true))
		b.WriteString(`<w:tbl><w:tblPr><w:tblBorders><w:top w:val="single" w:sz="4"/><w:bottom w:val="single" w:sz="4"/><w:left w:val="single" w:sz="4"/><w:right w:val="single" w:sz="4"/><w:insideH w:val="single" w:sz="4"/><w:insideV w:val="single" w:sz="4"/></w:tblBorders></w:tblPr>`)
		if len(tbl.Headers) > 0 {
			b.WriteString("<w:tr>")
			for _, h := range tbl.Headers {
				b.WriteString("<w:tc>" + pXML(h, "", true) + "</w:tc>")
			}
			b.WriteString("</w:tr>")
		}
		for _, row := range tbl.Rows {
			b.WriteString("<w:tr>")
			for _, cell := range row {
				b.WriteString("<w:tc>" + pXML(cell, "", false) + "</w:tc>")
			}
			b.WriteString("</w:tr>")
		}
		b.WriteString("</w:tbl>")
	}

	writeBody := func(bodyText string) {
		for _, line := range strings.Split(bodyText, "\n") {
			t := strings.TrimSpace(line)
			if t == "" {
				continue
			}
			isSub := strings.HasPrefix(t, "###")
			clean := strings.TrimSpace(strings.TrimLeft(t, "#"))
			st := ""
			if isSub {
				st = "Heading2"
			}
			b.WriteString(pXML(clean, st, isSub))
		}
	}

	for _, sec := range doc.Sections {
		b.WriteString(pXML(fmt.Sprintf("%s. %s", sec.Code, sec.Title), "Heading1", true))
		writeBody(sec.Body)
		for _, tbl := range sec.Tables {
			writeTbl(tbl)
		}
		for _, fig := range sec.Figures {
			writeFigure(fig)
		}
		for _, sub := range sec.SubSections {
			b.WriteString(pXML(fmt.Sprintf("%s %s", sub.Code, sub.Title), "Heading2", true))
			writeBody(sub.Body)
			if sub.SearchStrategy != nil {
				if sub.SearchStrategy.Mode == "per_rq" {
					rows := make([][]string, 0, len(sub.SearchStrategy.PerRQRows))
					for _, r := range sub.SearchStrategy.PerRQRows {
						rows = append(rows, []string{r.RQCode, r.Database, r.Query})
					}
					writeTbl(core.TableBlock{
						Caption: "Cadenas de búsqueda por pregunta de investigación",
						Headers: []string{"RQ#", "Base de Datos", "Cadena de Búsqueda"},
						Rows:    rows,
					})
				} else if strings.TrimSpace(sub.SearchStrategy.MasterQuery) != "" {
					b.WriteString(pXML("Cadena de búsqueda maestra: "+sub.SearchStrategy.MasterQuery, "", true))
				}
			}
			if sub.ExclusionDesign != nil {
				if img, ok := ResolveImage(images, "exclusion_chart", ""); ok {
					embedImg(img, sub.ExclusionDesign.Title)
				}
			}
			if sub.SLRExecutionSummary != nil {
				if img, ok := ResolveImage(images, "slr_exec_summary", ""); ok {
					embedImg(img, sub.SLRExecutionSummary.Title)
				}
			}
			if sub.ChartBlock != nil {
				if img, ok := ResolveImage(images, "chart_"+sub.ID, ""); ok {
					embedImg(img, sub.ChartBlock.Title)
				}
			}
			for _, tbl := range sub.Tables {
				writeTbl(tbl)
			}
			for _, fig := range sub.Figures {
				writeFigure(fig)
			}
		}
	}

	b.WriteString(pXML(fmt.Sprintf("REFERENCIAS (%s)", style), "Heading1", true))
	for i, r := range entries {
		b.WriteString(pXML(r.FormatBibliography(i+1, style), "", false))
	}

	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><w:body>%s<w:sectPr><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1440" w:right="1440" w:bottom="1440" w:left="1440"/></w:sectPr></w:body></w:document>`, b.String())
}

func buildDocRelsXML(mediaList []docxMedia) string {
	var rels strings.Builder
	rels.WriteString(`  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>` + "\n")
	for _, m := range mediaList {
		fmt.Fprintf(&rels, `  <Relationship Id="%s" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="%s"/>`+"\n", m.relID, m.target)
	}
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
%s</Relationships>`, rels.String())
}

const contentTypesXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Default Extension="xml" ContentType="application/xml"/>
  <Default Extension="png" ContentType="image/png"/>
  <Default Extension="jpg" ContentType="image/jpeg"/>
  <Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
  <Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/>
</Types>`

const relsXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>
</Relationships>`

const stylesXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:style w:type="paragraph" w:styleId="Title"><w:name w:val="Title"/><w:rPr><w:b/><w:sz w:val="32"/></w:rPr></w:style>
  <w:style w:type="paragraph" w:styleId="Heading1"><w:name w:val="heading 1"/><w:rPr><w:b/><w:sz w:val="26"/></w:rPr></w:style>
  <w:style w:type="paragraph" w:styleId="Heading2"><w:name w:val="heading 2"/><w:rPr><w:b/><w:sz w:val="22"/></w:rPr></w:style>
</w:styles>`
