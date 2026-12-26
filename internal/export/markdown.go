package export

import (
	"archive/zip"
	"bytes"
	"cientificeditor/internal/core"
	"cientificeditor/internal/refs"
	"fmt"
	"strings"
)

// Markdown genera el contenido Markdown referenciando las imágenes en `images/<archivo>`.
func Markdown(doc *core.ScientificDocument, entries []refs.ReferenceEntry, style refs.CitationStyle, proto *core.DoctoralProtocol) string {
	md, _ := buildMarkdownWithImages(doc, entries, style, proto, nil)
	return md
}

// MarkdownBundleZIP exporta `articulo_cientifico.md` junto con la carpeta `images/`
// conteniendo todas las imágenes referenciadas en el documento Markdown.
func MarkdownBundleZIP(doc *core.ScientificDocument, entries []refs.ReferenceEntry, style refs.CitationStyle, proto *core.DoctoralProtocol, images map[string]ExportImage) ([]byte, error) {
	md, usedImages := buildMarkdownWithImages(doc, entries, style, proto, images)

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	w, err := zw.Create("articulo_cientifico.md")
	if err != nil {
		return nil, err
	}
	if _, err := w.Write([]byte(md)); err != nil {
		return nil, err
	}

	written := map[string]bool{}
	for _, img := range usedImages {
		if written[img.Filename] || len(img.PNGBytes) == 0 {
			continue
		}
		written[img.Filename] = true
		iw, err := zw.Create("images/" + img.Filename)
		if err != nil {
			return nil, err
		}
		if _, err := iw.Write(img.PNGBytes); err != nil {
			return nil, err
		}
	}

	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func buildMarkdownWithImages(
	doc *core.ScientificDocument,
	entries []refs.ReferenceEntry,
	style refs.CitationStyle,
	proto *core.DoctoralProtocol,
	images map[string]ExportImage,
) (string, []ExportImage) {
	var b strings.Builder
	var used []ExportImage

	b.WriteString("---\n")
	fmt.Fprintf(&b, "title: %q\n", doc.Title)
	fmt.Fprintf(&b, "journal: %q\n", doc.Journal)
	fmt.Fprintf(&b, "doi: %q\n", doc.DOI)
	fmt.Fprintf(&b, "citation_style: %q\n", style)
	fmt.Fprintf(&b, "protocol: %q\n", proto.Methodology)
	b.WriteString("---\n\n")

	fmt.Fprintf(&b, "# %s\n\n", doc.Title)
	if len(doc.Authors) > 0 {
		var names []string
		for _, a := range doc.Authors {
			names = append(names, fmt.Sprintf("**%s** (%s)", a.Name, a.Affiliation))
		}
		b.WriteString(strings.Join(names, " · ") + "\n\n")
	}

	b.WriteString("## RESUMEN\n\n" + doc.AbstractText + "\n\n")
	if len(doc.Keywords) > 0 {
		fmt.Fprintf(&b, "**TÉRMINOS DEL ÍNDICE:** %s\n\n", strings.Join(doc.Keywords, ", "))
	}

	writeTable := func(tbl core.TableBlock) {
		fmt.Fprintf(&b, "**%s**\n\n", tbl.Caption)
		if len(tbl.Headers) > 0 {
			b.WriteString("| " + strings.Join(tbl.Headers, " | ") + " |\n")
			sep := make([]string, len(tbl.Headers))
			for i := range sep {
				sep[i] = "---"
			}
			b.WriteString("| " + strings.Join(sep, " | ") + " |\n")
			for _, row := range tbl.Rows {
				b.WriteString("| " + strings.Join(row, " | ") + " |\n")
			}
			b.WriteString("\n")
		}
	}

	writeFigure := func(fig core.FigureBlock) {
		lookupKey := fig.ID
		if fig.IsSLRDiagram {
			lookupKey = "slr_diagram"
		} else if fig.IsExcalidraw {
			lookupKey = "excalidraw"
		}
		if img, ok := ResolveImage(images, lookupKey, fig.FilePath); ok {
			used = append(used, img)
			fmt.Fprintf(&b, "![%s](images/%s)\n*%s*\n\n", fig.Caption, img.Filename, fig.Caption)
		} else {
			fname := sanitizeFilename(fig.FilePath)
			if fname == "" {
				fname = "figura.png"
			}
			fmt.Fprintf(&b, "![%s](images/%s)\n*%s*\n\n", fig.Caption, fname, fig.Caption)
		}
	}

	for _, sec := range doc.Sections {
		fmt.Fprintf(&b, "## %s. %s\n\n%s\n\n", sec.Code, sec.Title, sec.Body)
		for _, tbl := range sec.Tables {
			writeTable(tbl)
		}
		for _, fig := range sec.Figures {
			writeFigure(fig)
		}
		for _, sub := range sec.SubSections {
			fmt.Fprintf(&b, "### %s %s\n\n%s\n\n", sub.Code, sub.Title, sub.Body)
			if sub.SearchStrategy != nil {
				if sub.SearchStrategy.Mode == "per_rq" {
					b.WriteString("**Cadenas de búsqueda por pregunta de investigación:**\n\n| RQ# | Base de Datos | Cadena de Búsqueda |\n| --- | --- | --- |\n")
					for _, row := range sub.SearchStrategy.PerRQRows {
						fmt.Fprintf(&b, "| %s | %s | `%s` |\n", row.RQCode, row.Database, row.Query)
					}
					b.WriteString("\n")
				} else if strings.TrimSpace(sub.SearchStrategy.MasterQuery) != "" {
					fmt.Fprintf(&b, "**Cadena de búsqueda maestra:**\n\n```text\n%s\n```\n\n", sub.SearchStrategy.MasterQuery)
				}
			}
			if sub.ExclusionDesign != nil {
				if img, ok := ResolveImage(images, "exclusion_chart", ""); ok {
					used = append(used, img)
					fmt.Fprintf(&b, "![%s](images/%s)\n*%s*\n\n", sub.ExclusionDesign.Title, img.Filename, sub.ExclusionDesign.Title)
				}
			}
			if sub.SLRExecutionSummary != nil {
				if img, ok := ResolveImage(images, "slr_exec_summary", ""); ok {
					used = append(used, img)
					fmt.Fprintf(&b, "![%s](images/%s)\n*%s*\n\n", sub.SLRExecutionSummary.Title, img.Filename, sub.SLRExecutionSummary.Title)
				}
			}
			if sub.ChartBlock != nil {
				if img, ok := ResolveImage(images, "chart_"+sub.ID, ""); ok {
					used = append(used, img)
					fmt.Fprintf(&b, "![%s](images/%s)\n*%s*\n\n", sub.ChartBlock.Title, img.Filename, sub.ChartBlock.Title)
				}
			}
			for _, tbl := range sub.Tables {
				writeTable(tbl)
			}
			for _, fig := range sub.Figures {
				writeFigure(fig)
			}
		}
	}

	fmt.Fprintf(&b, "## PROTOCOLO DOCTORAL (%s)\n\n", proto.Methodology)
	fmt.Fprintf(&b, "- Identificados: %d | Sin duplicados: %d | Texto completo: %d | Snowballing: +%d | **Total Incluidos: %d**\n",
		proto.Prisma.IdentifiedDatabases, proto.Prisma.AfterDuplicates(), proto.Prisma.FullTextAssessed(), proto.Prisma.AddedBySnowballing, proto.Prisma.FinalIncludedTotal())
	fmt.Fprintf(&b, "- Calidad Doctoral: **%.1f%%** · Kappa de Cohen (κ): **%.3f**\n\n", proto.QualityPercentage(), proto.CohensKappa())

	fmt.Fprintf(&b, "## REFERENCIAS (%s)\n\n", style)
	for i, r := range entries {
		b.WriteString(r.FormatBibliography(i+1, style) + "\n\n")
	}

	if len(doc.Authors) > 0 {
		b.WriteString("## BIOGRAFÍAS DE LOS AUTORES\n\n")
		for _, a := range doc.Authors {
			if strings.TrimSpace(a.Biography) != "" {
				fmt.Fprintf(&b, "**%s**: %s\n\n", a.Name, a.Biography)
			}
		}
	}
	return b.String(), used
}
