package refs

import (
	"strings"
	"testing"
)

func TestImportersAndNeuralNetwork(t *testing.T) {
	bib := `@article{smith2024, title={Neural Graphs for SLR}, author={John Smith and Maria Lopez}, year={2024}, journal={IEEE Access}, pages={10--20}, keywords={SLR, Big Data}}`
	b := ImportBibTeX(bib)
	if len(b) != 1 || !strings.HasPrefix(b[0].FormatBibliography(1, StyleIEEE), "[1] John Smith, Maria Lopez") {
		t.Fatalf("unexpected bibtex result: %+v", b)
	}

	ris := "TY  - JOUR\nTI  - Smart Grid SOA\nAU  - Doe, Jane\nPY  - 2023\nJO  - Energies\nER  -\n"
	if len(ImportRIS(ris)) != 1 {
		t.Fatalf("expected 1 RIS entry")
	}

	csvRaw := "Title,Authors,Year,Source title,DOI\n\"SOA Buildings\",\"A. Perez; B. Ruiz\",2022,\"IEEE Access\",10.1109/test\n"
	c, err := ImportCSV(csvRaw)
	if err != nil || len(c) != 1 {
		t.Fatalf("expected 1 CSV entry, err=%v", err)
	}

	zot := `[{"data":{"itemType":"journalArticle","title":"PRISMA 2020","creators":[{"firstName":"M.","lastName":"Page"}],"date":"2021","publicationTitle":"BMJ"}}]`
	z, err := ImportZoteroJSON(zot)
	if err != nil || len(z) != 1 {
		t.Fatalf("expected 1 Zotero entry, err=%v", err)
	}

	net := BuildNeuralNetwork(DefaultSampleReferences())
	if len(net.Nodes) != 7 || len(net.Edges) == 0 {
		t.Fatalf("expected connected neural network, got nodes=%d edges=%d", len(net.Nodes), len(net.Edges))
	}
}
