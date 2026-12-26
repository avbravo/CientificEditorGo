package core

import (
	"fmt"
	"strings"
)

type AcademicSuggestion struct {
	Severity     string `json:"severity"` // "error" | "warning" | "tip"
	SectionIndex int    `json:"sectionIndex"` // -1 = Resumen/Metadatos
	SectionLabel string `json:"sectionLabel"`
	Message      string `json:"message"`
	QuickFixFrom string `json:"quickFixFrom,omitempty"`
	QuickFixTo   string `json:"quickFixTo,omitempty"`
}

func AnalyzeDocument(doc *ScientificDocument, totalRefs int) []AcademicSuggestion {
	var out []AcademicSuggestion

	absWords := len(strings.Fields(doc.AbstractText))
	if absWords < 100 {
		out = append(out, AcademicSuggestion{
			Severity:     "warning",
			SectionIndex: -1,
			SectionLabel: "Resumen",
			Message:      fmt.Sprintf("El resumen tiene %d palabras. Se recomiendan 150–250 palabras para revistas Q1 (IEEE Access).", absWords),
		})
	} else if absWords > 260 {
		out = append(out, AcademicSuggestion{
			Severity:     "warning",
			SectionIndex: -1,
			SectionLabel: "Resumen",
			Message:      fmt.Sprintf("El resumen excede el límite habitual (%d palabras > 250).", absWords),
		})
	}

	if len(doc.Keywords) < 4 {
		out = append(out, AcademicSuggestion{
			Severity:     "tip",
			SectionIndex: -1,
			SectionLabel: "Términos del Índice",
			Message:      "Agrega al menos 4–6 palabras clave para mejorar la indexación en Scopus/IEEE.",
		})
	}

	rules := [][3]string{
		{"en el día de hoy", "actualmente", "Evita la perífrasis coloquial 'en el día de hoy'; usa 'actualmente'."},
		{"a nivel de", "en términos de", "Muletilla frecuente 'a nivel de'; prefiere 'en términos de'."},
		{"básicamente", "fundamentalmente", "Evita 'básicamente' en redacción científica; usa 'fundamentalmente'."},
		{"obviamente", "de manera evidente", "Evita juicios subjetivos como 'obviamente' en artículos científicos."},
		{"muchas veces", "con frecuencia", "Prefiere 'con frecuencia' en lugar de 'muchas veces'."},
		{"un montón de", "una gran cantidad de", "Expresión informal 'un montón de'; reemplaza por 'una gran cantidad de'."},
	}

	for idx, sec := range doc.Sections {
		label := FormatSectionHeader(sec)
		lower := strings.ToLower(sec.Body)

		for _, r := range rules {
			if strings.Contains(lower, r[0]) {
				out = append(out, AcademicSuggestion{
					Severity:     "tip",
					SectionIndex: idx,
					SectionLabel: label,
					Message:      r[2],
					QuickFixFrom: r[0],
					QuickFixTo:   r[1],
				})
			}
		}

		words := strings.Fields(sec.Body)
		for i := 0; i+1 < len(words); i++ {
			a := strings.ToLower(strings.Trim(words[i], ".,;:()\"'"))
			b := strings.ToLower(strings.Trim(words[i+1], ".,;:()\"'"))
			if len(a) >= 2 && a == b {
				dup := words[i] + " " + words[i+1]
				out = append(out, AcademicSuggestion{
					Severity:     "error",
					SectionIndex: idx,
					SectionLabel: label,
					Message:      fmt.Sprintf("Palabra duplicada detectada: \"%s\".", dup),
					QuickFixFrom: dup,
					QuickFixTo:   words[i],
				})
				break
			}
		}

		for _, sentence := range strings.FieldsFunc(sec.Body, func(r rune) bool { return r == '.' || r == ';' }) {
			wc := len(strings.Fields(sentence))
			if wc > 42 {
				out = append(out, AcademicSuggestion{
					Severity:     "warning",
					SectionIndex: idx,
					SectionLabel: label,
					Message:      fmt.Sprintf("Oración muy extensa (%d palabras). Divide en dos frases para mayor claridad.", wc),
				})
				break
			}
		}

		if (sec.Code == "I" || sec.Code == "II") && !strings.Contains(sec.Body, "[") && !strings.Contains(sec.Body, "(") {
			out = append(out, AcademicSuggestion{
				Severity:     "warning",
				SectionIndex: idx,
				SectionLabel: label,
				Message:      "Esta sección no contiene citas bibliográficas. Respalda las afirmaciones con referencias.",
			})
		}

		if totalRefs > 0 {
			for _, cit := range ExtractNumericCitations(sec.Body) {
				if cit == 0 || cit > totalRefs {
					out = append(out, AcademicSuggestion{
						Severity:     "error",
						SectionIndex: idx,
						SectionLabel: label,
						Message:      fmt.Sprintf("La cita [%d] no existe en la biblioteca de referencias (total actual: %d).", cit, totalRefs),
					})
				}
			}
		}

		// Validar también todas las sub-áreas y sus tablas
		for _, sub := range sec.SubSections {
			subLabel := fmt.Sprintf("%s → %s %s", sec.Code, sub.Code, sub.Title)
			if totalRefs > 0 {
				for _, cit := range ExtractNumericCitations(sub.Body) {
					if cit == 0 || cit > totalRefs {
						out = append(out, AcademicSuggestion{
							Severity:     "error",
							SectionIndex: idx,
							SectionLabel: subLabel,
							Message:      fmt.Sprintf("La cita [%d] en '%s' no existe en las referencias (total: %d).", cit, sub.Title, totalRefs),
						})
					}
				}
				for _, tbl := range sub.Tables {
					for _, row := range tbl.Rows {
						for _, cell := range row {
							for _, cit := range ExtractNumericCitations(cell) {
								if cit == 0 || cit > totalRefs {
									out = append(out, AcademicSuggestion{
										Severity:     "error",
										SectionIndex: idx,
										SectionLabel: subLabel,
										Message:      fmt.Sprintf("La cita [%d] en tabla '%s' no existe en las referencias (total: %d).", cit, tbl.Caption, totalRefs),
									})
								}
							}
						}
					}
				}
			}
		}
	}

	return out
}
