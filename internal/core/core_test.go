package core

import "testing"

func TestDocumentSearchAndLinter(t *testing.T) {
	doc := NewIEEESLRTemplate()
	before := doc.ComputeStats().TotalWords
	if before < 50 {
		t.Fatalf("expected >50 words, got %d", before)
	}

	replaced := doc.FindAndReplaceAll("SOA", "SOA-Mod", true)
	if replaced == 0 {
		t.Fatalf("expected at least 1 SOA replacement")
	}

	doc.Sections[0].Body = "En el día de hoy la la arquitectura es básicamente buena [99]."
	issues := AnalyzeDocument(&doc, 5)
	if len(issues) < 3 {
		t.Fatalf("expected >=3 linter suggestions, got %d", len(issues))
	}
}

func TestDoctoralProtocolMetrics(t *testing.T) {
	p := DefaultDoctoralProtocol()
	if got := p.Prisma.FinalIncludedTotal(); got != 97 {
		t.Fatalf("expected 97 final papers, got %d", got)
	}
	if k := p.CohensKappa(); k < 0.9 {
		t.Fatalf("expected kappa > 0.9, got %f", k)
	}
	if q := p.QualityPercentage(); q < 80 {
		t.Fatalf("expected quality > 80%%, got %f", q)
	}

	res := NewDoctoralResearchTemplate()
	if len(res.Sections) < 6 {
		t.Fatalf("expected >=6 sections in doctoral research template, got %d", len(res.Sections))
	}
}
