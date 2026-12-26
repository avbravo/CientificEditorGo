package core

import "math"

type PicocFrame struct {
	Population   string `json:"population"`
	Intervention string `json:"intervention"`
	Comparison   string `json:"comparison"`
	Outcome      string `json:"outcome"`
	Context      string `json:"context"`
}

type ResearchQuestion struct {
	Code      string `json:"code"`
	Question  string `json:"question"`
	Rationale string `json:"rationale"`
}

type DatabaseSource struct {
	Name       string `json:"name"`
	Identified int    `json:"identified"`
	Selected   int    `json:"selected"`
}

type SelectionCriterion struct {
	Code          string `json:"code"`
	IsInclusion   bool   `json:"isInclusion"`
	Description   string `json:"description"`
	ExcludedCount int    `json:"excludedCount"`
}

type PrismaFlowMetrics struct {
	IdentifiedDatabases   int `json:"identifiedDatabases"`
	DuplicatesRemoved     int `json:"duplicatesRemoved"`
	ExcludedTitleAbstract int `json:"excludedTitleAbstract"`
	ExcludedFullText      int `json:"excludedFullText"`
	AddedBySnowballing    int `json:"addedBySnowballing"`
}

func (p PrismaFlowMetrics) AfterDuplicates() int {
	return max(0, p.IdentifiedDatabases-p.DuplicatesRemoved)
}
func (p PrismaFlowMetrics) FullTextAssessed() int {
	return max(0, p.AfterDuplicates()-p.ExcludedTitleAbstract)
}
func (p PrismaFlowMetrics) IncludedPhase1() int {
	return max(0, p.FullTextAssessed()-p.ExcludedFullText)
}
func (p PrismaFlowMetrics) FinalIncludedTotal() int {
	return p.IncludedPhase1() + p.AddedBySnowballing
}

type QualityCriterion struct {
	Code     string  `json:"code"`
	Question string  `json:"question"`
	Score    float64 `json:"score"` // 0 | 0.5 | 1
}

type DoctoralProtocol struct {
	Methodology       string               `json:"methodology"` // "SLR (Kitchenham)" | "SMS (Petersen)" | "PRISMA 2020 (Doctoral)"
	Picoc             PicocFrame           `json:"picoc"`
	ResearchQuestions []ResearchQuestion   `json:"researchQuestions"`
	BooleanQuery      string               `json:"booleanQuery"`
	Databases         []DatabaseSource     `json:"databases"`
	Criteria          []SelectionCriterion `json:"criteria"`
	Prisma            PrismaFlowMetrics    `json:"prisma"`
	QualityChecklist  []QualityCriterion   `json:"qualityChecklist"`
	KappaMatrix       [4]int               `json:"kappaMatrix"` // [bothIn, r1Only, r2Only, bothOut]
}

func DefaultDoctoralProtocol() DoctoralProtocol {
	return DoctoralProtocol{
		Methodology: "PRISMA 2020 (Doctoral)",
		Picoc: PicocFrame{
			Population:   "Edificios inteligentes y sistemas BMS",
			Intervention: "Arquitectura Orientada a Servicios (SOA) y Big Data",
			Comparison:   "Sistemas BMS propietarios tradicionales",
			Outcome:      "Interoperabilidad, versatilidad y eficiencia energética",
			Context:      "Revisión sistemática en ingeniería de software (2014–2026)",
		},
		ResearchQuestions: []ResearchQuestion{
			{Code: "RQ1", Question: "¿Qué características representan mejor una arquitectura que permite la gestión de big data en edificios?", Rationale: "Dimensiones 5V"},
			{Code: "RQ2", Question: "¿Cuáles son los requerimientos funcionales (FR) y no funcionales (NFR) utilizados?", Rationale: "Taxonomía FR1–FR8 y NFR1–NFR6"},
			{Code: "RQ3", Question: "¿Qué implementaciones de arquitecturas orientadas a servicios se han desarrollado?", Rationale: "SOA, Middleware y Microservicios"},
		},
		BooleanQuery: `("building energy efficiency" OR "building energy consumption" OR "energy efficient building") AND ("software architecture" OR "service-oriented architecture" OR "Big data" OR "SOA")`,
		Databases: []DatabaseSource{
			{Name: "Scopus", Identified: 1293, Selected: 29},
			{Name: "Web of Science", Identified: 37, Selected: 3},
			{Name: "Google Scholar", Identified: 3580, Selected: 13},
			{Name: "SpringerLink", Identified: 225, Selected: 6},
			{Name: "ScienceDirect", Identified: 488, Selected: 18},
			{Name: "IEEE Xplore", Identified: 153, Selected: 6},
			{Name: "ACM Digital Lib", Identified: 27, Selected: 7},
		},
		Criteria: []SelectionCriterion{
			{Code: "IC1", IsInclusion: true, Description: "Estudios revisados por pares publicados en revistas o congresos indexados."},
			{Code: "E1", IsInclusion: false, Description: "Anterior al año 2014.", ExcludedCount: 633},
			{Code: "E2", IsInclusion: false, Description: "No relacionado con el contexto de investigación y áreas TIC.", ExcludedCount: 3615},
			{Code: "E3", IsInclusion: false, Description: "No presenta información sobre palabras clave o preguntas de investigación.", ExcludedCount: 1052},
			{Code: "E4", IsInclusion: false, Description: "No presenta arquitecturas, modelos, marcos de trabajo o propuestas.", ExcludedCount: 305},
		},
		Prisma: PrismaFlowMetrics{
			IdentifiedDatabases:   5803,
			DuplicatesRemoved:     633,
			ExcludedTitleAbstract: 4972,
			ExcludedFullText:      116,
			AddedBySnowballing:    15,
		},
		QualityChecklist: []QualityCriterion{
			{Code: "QA1", Question: "¿El protocolo define objetivos y preguntas RQ con marco PICOC?", Score: 1.0},
			{Code: "QA2", Question: "¿La cadena booleana es reproducible en al menos 4 bases de datos?", Score: 1.0},
			{Code: "QA3", Question: "¿Los criterios de inclusión/exclusión se aplicaron en doble ciego?", Score: 1.0},
			{Code: "QA4", Question: "¿Se reporta concordancia entre revisores (Cohen's Kappa κ ≥ 0.75)?", Score: 1.0},
			{Code: "QA5", Question: "¿Se documenta el diagrama de flujo PRISMA 2020 completo?", Score: 1.0},
			{Code: "QA6", Question: "¿Se realizó snowballing (revisión de referencias) de forma trazable?", Score: 1.0},
			{Code: "QA7", Question: "¿Se evalúan explícitamente las amenazas a la validez?", Score: 0.5},
			{Code: "QA8", Question: "¿Existe matriz de extracción de datos y síntesis cuantitativa/cualitativa?", Score: 1.0},
		},
		KappaMatrix: [4]int{78, 4, 3, 113},
	}
}

func (p *DoctoralProtocol) QualityPercentage() float64 {
	if len(p.QualityChecklist) == 0 {
		return 0
	}
	sum := 0.0
	for _, q := range p.QualityChecklist {
		sum += q.Score
	}
	return (sum / float64(len(p.QualityChecklist))) * 100.0
}

func (p *DoctoralProtocol) CohensKappa() float64 {
	a, b, c, d := float64(p.KappaMatrix[0]), float64(p.KappaMatrix[1]), float64(p.KappaMatrix[2]), float64(p.KappaMatrix[3])
	total := a + b + c + d
	if total == 0 {
		return 0
	}
	po := (a + d) / total
	pe := (((a + b) * (a + c)) + ((c + d) * (b + d))) / (total * total)
	if math.Abs(1.0-pe) < 1e-9 {
		return 1.0
	}
	return (po - pe) / (1.0 - pe)
}

type KanbanCard struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Stage    string `json:"stage"`
	Priority string `json:"priority"` // "Alta" | "Media" | "Baja"
	DueDate  string `json:"dueDate"`
	Column   string `json:"column"` // "todo" | "in_progress" | "review" | "done"
}

type KanbanBoard struct {
	Cards []KanbanCard `json:"cards"`
}

func DefaultKanbanBoard() KanbanBoard {
	return KanbanBoard{
		Cards: []KanbanCard{
			{ID: "k1", Title: "Definir preguntas RQ1–RQ3 y marco PICOC", Stage: "III. Metodología", Priority: "Alta", DueDate: "Semana 1", Column: "done"},
			{ID: "k2", Title: "Ejecutar cadena booleana en 7 bases de datos", Stage: "IV. Ejecución SLR", Priority: "Alta", DueDate: "Semana 2", Column: "in_progress"},
			{ID: "k3", Title: "Completar diagrama PRISMA 2020 y Kappa de Cohen", Stage: "Protocolo Doctoral", Priority: "Alta", DueDate: "Semana 3", Column: "review"},
			{ID: "k4", Title: "Redactar Discusión, Amenazas a la Validez y Tabla S1", Stage: "VI. Discusión", Priority: "Media", DueDate: "Semana 4", Column: "todo"},
		},
	}
}

type ExcalidrawElement struct {
	ID              string      `json:"id"`
	Type            string      `json:"type"` // rectangle | ellipse | diamond | arrow | text
	X               float64     `json:"x"`
	Y               float64     `json:"y"`
	Width           float64     `json:"width"`
	Height          float64     `json:"height"`
	StrokeColor     string      `json:"strokeColor"`
	BackgroundColor string      `json:"backgroundColor"`
	Text            string      `json:"text,omitempty"`
	Points          [][]float64 `json:"points,omitempty"`
}

type ExcalidrawDocument struct {
	Type     string              `json:"type"`
	Version  int                 `json:"version"`
	Source   string              `json:"source"`
	Elements []ExcalidrawElement `json:"elements"`
}

func DefaultExcalidrawDoc() ExcalidrawDocument {
	return ExcalidrawDocument{
		Type:    "excalidraw",
		Version: 2,
		Source:  "CientificEditor-Go",
		Elements: []ExcalidrawElement{
			{ID: "e1", Type: "rectangle", X: 60, Y: 100, Width: 185, Height: 72, StrokeColor: "#2563eb", BackgroundColor: "#dbeafe", Text: "1. Cadena de Búsqueda\n(7 Bases de Datos)"},
			{ID: "e2", Type: "arrow", X: 245, Y: 136, Width: 65, Height: 0, StrokeColor: "#475569", BackgroundColor: "transparent", Points: [][]float64{{0, 0}, {65, 0}}},
			{ID: "e3", Type: "diamond", X: 310, Y: 84, Width: 170, Height: 104, StrokeColor: "#d97706", BackgroundColor: "#fef3c7", Text: "2. Prefiltrado\nE1–E4"},
			{ID: "e4", Type: "arrow", X: 480, Y: 136, Width: 65, Height: 0, StrokeColor: "#475569", BackgroundColor: "transparent", Points: [][]float64{{0, 0}, {65, 0}}},
			{ID: "e5", Type: "ellipse", X: 545, Y: 96, Width: 185, Height: 80, StrokeColor: "#059669", BackgroundColor: "#d1fae5", Text: "3. Artículos Finales\n+ Snowballing"},
		},
	}
}
