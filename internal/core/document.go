package core

import (
	"fmt"
	"strings"
)

type AuthorInfo struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Affiliation     string `json:"affiliation"`
	Email           string `json:"email"`
	Orcid           string `json:"orcid"`
	IsCorresponding bool   `json:"isCorresponding"`
	Biography       string `json:"biography"`
}

type TableBlock struct {
	ID      string     `json:"id"`
	Caption string     `json:"caption"`
	Headers []string   `json:"headers"`
	Rows    [][]string `json:"rows"`
}

type FigureBlock struct {
	ID           string `json:"id"`
	Caption      string `json:"caption"`
	FilePath     string `json:"filePath"`
	IsExcalidraw bool   `json:"isExcalidraw"`
	IsSLRDiagram bool   `json:"isSlrDiagram,omitempty"`
}

// SearchQueryRow representa una cadena de búsqueda asociada a una pregunta RQ o base de datos.
type SearchQueryRow struct {
	RQCode   string `json:"rqCode"`
	Database string `json:"database"`
	Query    string `json:"query"`
}

// SearchStrategyBlock almacena la cadena maestra o la tabla de cadenas por pregunta RQ.
type SearchStrategyBlock struct {
	Mode        string           `json:"mode"` // "master" | "per_rq"
	MasterQuery string           `json:"masterQuery"`
	PerRQRows   []SearchQueryRow `json:"perRqRows"`
}

// ExclusionFlowDesigner configura la Gráfica de Totales y Exclusiones (FIGURA 2 — Pre-filtering + Full-Text Filter).
type ExclusionFlowDesigner struct {
	Title           string `json:"title"`
	TotalIdentified int    `json:"totalIdentified"`
	PreExclE1       int    `json:"preExclE1"`
	PreExclE2       int    `json:"preExclE2"`
	PreExclE3       int    `json:"preExclE3"`
	PreExclE4       int    `json:"preExclE4"`
	FullExclE2      int    `json:"fullExclE2"`
	FullExclE3      int    `json:"fullExclE3"`
	FullExclE4      int    `json:"fullExclE4"`
	AccentColor     string `json:"accentColor"`
}

// ChartDataItem representa una fila de datos (etiqueta y valor) para gráficas de barras o pastel.
type ChartDataItem struct {
	Label string `json:"label"`
	Value int    `json:"value"`
}

// ChartBlock configura una gráfica de barras o de pastel generada desde una tabla editable en el editor
// (en el documento final y exportaciones solo se muestra la gráfica, no la tabla de entrada).
type ChartBlock struct {
	Type        string          `json:"type"` // "bar" | "pie"
	TableTitle  string          `json:"tableTitle"`
	Title       string          `json:"title"`
	LabelHeader string          `json:"labelHeader"`
	ValueHeader string          `json:"valueHeader"`
	AccentColor string          `json:"accentColor"`
	Items       []ChartDataItem `json:"items"`
}

// SLRExecutionRow representa una fila por base de datos para FIGURA 3 (Resumen de ejecución SLR).
type SLRExecutionRow struct {
	Database       string `json:"database"`
	SearchQuery    int    `json:"searchQuery"`
	FilterExcluded int    `json:"filterExcluded"`
	RelevantPapers int    `json:"relevantPapers"`
}

// SLRExecutionSummary configura FIGURA 3 (Resumen de la ejecución de la SLR en Primera y Segunda Fase).
type SLRExecutionSummary struct {
	Title                  string            `json:"title"`
	AccentColor            string            `json:"accentColor"`
	Rows                   []SLRExecutionRow `json:"rows"`
	ReferenceReview        int               `json:"referenceReview"`
	SecondPhaseRelevant    int               `json:"secondPhaseRelevant"`
}

// SubSection representa una sub-área estructurada dentro de una sección (ej. A. TRABAJOS RELACIONADOS, 1) PALABRAS CLAVE).
type SubSection struct {
	ID                  string                 `json:"id"`
	Code                string                 `json:"code"`  // ej. "A.", "B.", "B.1)", "B.2)"
	Title               string                 `json:"title"` // ej. "TRABAJOS RELACIONADOS"
	GuidanceHint        string                 `json:"guidanceHint"`
	Body                string                 `json:"body"`
	Tables              []TableBlock           `json:"tables"`
	Figures             []FigureBlock          `json:"figures"`
	SearchStrategy      *SearchStrategyBlock   `json:"searchStrategy,omitempty"`
	HasSLRDiagram       bool                   `json:"hasSlrDiagram,omitempty"`
	HasDataSources      bool                   `json:"hasDataSources,omitempty"`
	ExclusionDesign     *ExclusionFlowDesigner `json:"exclusionDesign,omitempty"`
	SLRExecutionSummary *SLRExecutionSummary   `json:"slrExecutionSummary,omitempty"`
	ChartBlock          *ChartBlock            `json:"chartBlock,omitempty"`
	RQCode              string                 `json:"rqCode,omitempty"`
}

type ArticleSection struct {
	ID           string        `json:"id"`
	Code         string        `json:"code"`
	Title        string        `json:"title"`
	GuidanceHint string        `json:"guidanceHint"`
	Body         string        `json:"body"`
	SubSections  []SubSection  `json:"subSections"`
	Tables       []TableBlock  `json:"tables"`
	Figures      []FigureBlock `json:"figures"`
}

type DocumentStats struct {
	TotalWords      int `json:"totalWords"`
	TotalChars      int `json:"totalChars"`
	AbstractWords   int `json:"abstractWords"`
	TotalTables     int `json:"totalTables"`
	TotalFigures    int `json:"totalFigures"`
	InlineCitations int `json:"inlineCitations"`
}

type ScientificDocument struct {
	Title        string           `json:"title"`
	Journal      string           `json:"journal"`
	DOI          string           `json:"doi"`
	Authors      []AuthorInfo     `json:"authors"`
	AbstractText string           `json:"abstractText"`
	Keywords     []string         `json:"keywords"`
	Sections     []ArticleSection `json:"sections"`
}

// NewIEEESLRTemplate crea la plantilla científica doctoral estructurada en bloques y sub-bloques
// siguiendo fielmente el artículo guía IEEE Access SLR.
func NewIEEESLRTemplate() ScientificDocument {
	return ScientificDocument{
		Title:        "Hacia una arquitectura orientada a servicios para la eficiencia energética de edificios: una revisión sistemática",
		Journal:      "IEEE Access",
		DOI:          "10.1109/ACCESS.2026.0000000",
		AbstractText: "Actualmente, los edificios inteligentes generan grandes volúmenes de datos debido a los múltiples dispositivos y equipos disponibles. Por ello, implementan sistemas de gestión de edificios (BMS) que presentan limitaciones de interoperabilidad y escalabilidad ante big data. En este estudio realizamos una revisión sistemática de la literatura siguiendo el protocolo de Kitchenham y PRISMA 2020 para identificar y analizar requerimientos funcionales y no funcionales de una arquitectura orientada a servicios (SOA) orientada a la eficiencia energética de edificios.",
		Keywords: []string{
			"Aplicaciones de Big Data",
			"Edificios",
			"Eficiencia energética",
			"Gestión de la energía",
			"Ingeniería de sistemas orientados a servicios",
			"Arquitectura de software",
		},
		Authors: []AuthorInfo{
			{
				ID:              "auth-1",
				Name:            "Investigador Principal",
				Affiliation:     "Departamento de Ciencias de la Computación",
				Email:           "autor@universidad.edu",
				Orcid:           "0000-0000-0000-0000",
				IsCorresponding: true,
				Biography:       "Doctorando en Ingeniería de la Información y del Conocimiento. Sus líneas de investigación incluyen arquitecturas de software, IA y sistemas distribuidos.",
			},
		},
		Sections: []ArticleSection{
			{
				ID:           "sec-1",
				Code:         "I",
				Title:        "INTRODUCCIÓN",
				GuidanceHint: "Contextualiza el problema global, el vacío de conocimiento, el objetivo de la revisión sistemática (Kitchenham/PRISMA) y la organización de las secciones del artículo.",
				Body:         "Los edificios son responsables de más de un tercio del consumo total de energía en el mundo [1]. Sin embargo, los sistemas tradicionales de gestión de edificios (BMS) presentan serias limitaciones de integración ante grandes volúmenes de datos [4], [5]. Por tales razones, realizamos una revisión sistemática de la literatura (SLR) utilizando el procedimiento metodológico propuesto por Kitchenham [2].\n\nEste artículo está organizado de la siguiente manera: La Sección II describe los trabajos relacionados y la motivación. La Sección III detalla la metodología SLR. La Sección IV resume la ejecución de la revisión. La Sección V presenta los resultados. La Sección VI discute los hallazgos y amenazas a la validez. La Sección VII propone futuras líneas de investigación y la Sección VIII presenta las conclusiones.",
				SubSections:  []SubSection{},
				Tables:       []TableBlock{},
				Figures:      []FigureBlock{},
			},
			{
				ID:           "sec-2",
				Code:         "II",
				Title:        "TRABAJOS RELACIONADOS Y MOTIVACIÓN",
				GuidanceHint: "Introduce brevemente las funcionalidades de software encontradas en la literatura y presenta las sub-áreas A (Trabajos Relacionados con Tabla 1) y B (Motivación).",
				Body:         "En esta sección describimos algunas de las diferentes funcionalidades de software (características) que son propuestas o incorporadas en los documentos encontrados. Además, explicamos la motivación para realizar esta SLR.",
				SubSections: []SubSection{
					{
						ID:           "sub-2a",
						Code:         "A.",
						Title:        "TRABAJOS RELACIONADOS",
						GuidanceHint: "Analiza los trabajos previos citando referencias existentes [#] y resume sus enfoques y funcionalidades en la TABLA 1.",
						Body:         "En [3], el enfoque basado en SOA se utilizó para permitir la interoperabilidad de sistemas heterogéneos en hogares inteligentes. Por su parte, en [6] se sentaron las bases de las arquitecturas orientadas a servicios, abordando reutilización, composición e interoperabilidad. Asimismo, en [4] y [5] se estudió el papel de big data en la gestión energética inteligente, mientras que en [7] se incorporó la arquitectura de microservicios para lograr versatilidad y escalabilidad. La Tabla 1 resume cada uno de los enfoques y funcionalidades de software aplicados en las investigaciones citadas.",
						Tables: []TableBlock{
							{
								ID:      "tbl-1",
								Caption: "TABLA 1. Resumen de los enfoques y funcionalidades de software en los trabajos citados.",
								Headers: []string{"Enfoque", "Funcionalidad de Software", "Refs."},
								Rows: [][]string{
									{"Gestión energética en hogares inteligentes", "Interoperabilidad y Flexibilidad", "[3]"},
									{"Gestión inteligente con Big Data", "Análisis masivo e Interoperabilidad", "[4], [5]"},
									{"Arquitecturas orientadas a servicios", "Reutilización, Composición e Interoperabilidad", "[6]"},
									{"Arquitectura basada en microservicios", "Versatilidad y Escalabilidad", "[7]"},
									{"Eficiencia energética en edificios", "Interoperabilidad y Versatilidad", "Nuestro trabajo"},
								},
							},
						},
						Figures: []FigureBlock{},
					},
					{
						ID:           "sub-2b",
						Code:         "B.",
						Title:        "MOTIVACIÓN",
						GuidanceHint: "Explica la brecha detectada en la literatura (ej. falta de versatilidad junto con interoperabilidad y big data) que motiva el estudio.",
						Body:         "Sobre esta base, los trabajos citados anteriormente no identifican ni reportan la versatilidad de forma integrada con la gestión de big data en edificios. Por lo tanto, esto nos motivó a realizar una SLR con el fin de identificar los requerimientos funcionales y no funcionales que permitan construir, integrar y desplegar servicios de forma escalable, interoperable y versátil.",
						Tables:       []TableBlock{},
						Figures:      []FigureBlock{},
					},
				},
				Tables:  []TableBlock{},
				Figures: []FigureBlock{},
			},
			{
				ID:           "sec-3",
				Code:         "III",
				Title:        "METODOLOGÍA",
				GuidanceHint: "Describe el enfoque metodológico (ej. Kitchenham [2]) y organiza las sub-áreas A (Preguntas RQ), B (Estrategia de Búsqueda + Cadenas + Figura 1), C (Selección) y D (Extracción).",
				Body:         "El enfoque metodológico utilizado para este estudio fue el propuesto por Kitchenham [2]. Limitamos nuestra SLR al contexto de la arquitectura orientada a servicios y las características de big data aplicables a la gestión energética de edificios [1]. En las siguientes subsecciones describimos las preguntas de investigación, la estrategia de búsqueda, los criterios de selección y el proceso de extracción de datos.",
				SubSections: []SubSection{
					{
						ID:           "sub-3a",
						Code:         "A.",
						Title:        "PREGUNTAS DE INVESTIGACIÓN",
						GuidanceHint: "Define las preguntas de investigación en la tabla de dos columnas | RQ# | Descripción |.",
						Body:         "En este trabajo nos enfocamos en los requerimientos (funcionales y no funcionales) para una SOA y las características de big data aplicables a la eficiencia energética de edificios. La Tabla 2 describe las preguntas de investigación a responder.",
						Tables: []TableBlock{
							{
								ID:      "tbl-2",
								Caption: "TABLA 2. Preguntas de investigación para la revisión sistemática.",
								Headers: []string{"RQ#", "Descripción"},
								Rows: [][]string{
									{"RQ1", "¿Qué características representan mejor una arquitectura que permite la gestión y aplicación de big data a la gestión energética de edificios?"},
									{"RQ2", "¿Cuáles son los requerimientos funcionales y no funcionales para los tipos de arquitecturas de software utilizados en la gestión energética de edificios?"},
									{"RQ3", "¿Qué implementaciones de arquitecturas de software orientadas a servicios se han desarrollado para la eficiencia energética de edificios?"},
								},
							},
						},
						Figures: []FigureBlock{},
					},
					{
						ID:           "sub-3b1",
						Code:         "B.1)",
						Title:        "ESTRATEGIA DE BÚSQUEDA — PALABRAS CLAVE DE BÚSQUEDA",
						GuidanceHint: "Describe las palabras clave del estado del arte y genera la gráfica del procedimiento de búsqueda (FIGURA 1).",
						Body:         "Para construir una cadena de búsqueda, fue necesario realizar un estudio en profundidad del estado del arte basado en las siguientes palabras clave: eficiencia energética de edificios, consumo energético de edificios, edificio de consumo eficiente, arquitectura de software, arquitectura orientada a servicios, SOA y big data.",
						Tables:       []TableBlock{},
						Figures: []FigureBlock{
							{
								ID:           "fig-slr-1",
								Caption:      "FIGURA 1. Diagrama del procedimiento de búsqueda para la ejecución de la SLR.",
								FilePath:     "diagramas/figura1_procedimiento_slr.svg",
								IsSLRDiagram: true,
							},
						},
						HasSLRDiagram: true,
					},
					{
						ID:           "sub-3b1-query",
						Code:         "B.1b)",
						Title:        "CADENA DE BÚSQUEDA",
						GuidanceHint: "Define la cadena booleana maestra o una tabla de cadenas por cada pregunta de investigación (RQ#). Se refleja automáticamente en la FIGURA 1.",
						Body:         "Luego, construimos la cadena de búsqueda combinando las palabras clave indicadas con operadores booleanos AND/OR:",
						Tables:       []TableBlock{},
						Figures:      []FigureBlock{},
						SearchStrategy: &SearchStrategyBlock{
							Mode:        "master",
							MasterQuery: `("building energy efficiency" OR "building energy consumption" OR "energy efficient building") AND ("software architecture" OR "service-oriented architecture" OR "Big data" OR "SOA")`,
							PerRQRows: []SearchQueryRow{
								{RQCode: "RQ1", Database: "Scopus / IEEE / WoS", Query: `("building energy efficiency") AND ("Big data" OR "5V" OR "analytics")`},
								{RQCode: "RQ2", Database: "Scopus / ScienceDirect", Query: `("building energy management") AND ("functional requirements" OR "non-functional requirements")`},
								{RQCode: "RQ3", Database: "IEEE / ACM / Springer", Query: `("service-oriented architecture" OR "SOA" OR "microservices") AND ("smart buildings")`},
							},
						},
					},
					{
						ID:             "sub-3b2",
						Code:           "B.2)",
						Title:          "FUENTES DE DATOS",
						GuidanceHint:   "Indica y edita las bases de datos científicas que alimentan las gráficas FIGURA 1 y FIGURA 2.",
						Body:           "Para recopilar la mayor cantidad posible de estudios relevantes, seleccionamos las principales bases de datos científicas: Scopus, Google Scholar, Web of Science, ScienceDirect, IEEE Xplore, SpringerLink y ACM Digital Lib.",
						Tables:         []TableBlock{},
						Figures:        []FigureBlock{},
						HasDataSources: true,
					},
					{
						ID:           "sub-3b3",
						Code:         "B.3)",
						Title:        "PROCEDIMIENTO DE BÚSQUEDA",
						GuidanceHint: "Detalla secuencialmente los 4 pasos del procedimiento de búsqueda (ejecución, prefiltrado, texto completo y revisión de referencias).",
						Body:         "Primero, se ejecutó la cadena de búsqueda en cada una de las bases de datos científicas seleccionadas. Segundo, se prefiltraron los títulos y resúmenes aplicando los criterios de selección. Tercero, se realizó una revisión completa de cada artículo preseleccionado. Cuarto, se revisaron las referencias de los textos completos (snowballing) para recuperar estudios seminales anteriores al rango inicial.",
						Tables:       []TableBlock{},
						Figures:      []FigureBlock{},
					},
					{
						ID:           "sub-3c",
						Code:         "C.",
						Title:        "SELECCIÓN DE ESTUDIOS",
						GuidanceHint: "Describe los criterios de exclusión aplicados y edita la tabla de criterios de exclusión (E1–E4).",
						Body:         "Para identificar los artículos relevantes en los pasos segundo y tercero del procedimiento de búsqueda, establecimos los siguientes criterios de exclusión:",
						Tables: []TableBlock{
							{
								ID:      "tbl-excl",
								Caption: "TABLA 3. Criterios de exclusión para la selección de estudios.",
								Headers: []string{"Código", "Criterio / Pregunta de Exclusión", "Fase"},
								Rows: [][]string{
									{"E1", "Anterior al año 2014.", "Prefiltrado"},
									{"E2", "No relacionado con el contexto de la investigación y áreas TIC.", "Prefiltrado / Texto Completo"},
									{"E3", "No presenta información sobre las palabras clave o preguntas de investigación.", "Prefiltrado / Texto Completo"},
									{"E4", "No presenta arquitecturas, modelos, marcos de trabajo o propuestas para eficiencia energética.", "Prefiltrado / Texto Completo"},
								},
							},
						},
						Figures: []FigureBlock{},
					},
					{
						ID:           "sub-3d",
						Code:         "D.",
						Title:        "EXTRACCIÓN DE DATOS",
						GuidanceHint: "Incluye el texto descriptivo, la lista con viñetas de preguntas de extracción y el Diseñador de la Gráfica de Totales y Exclusiones (FIGURA 2).",
						Body:         "Documentamos todo el proceso de búsqueda con los registros guardados en un gestor de referencias y creamos un formulario estructurado para recopilar la siguiente información:\n- ¿Presenta el artículo conceptos o definiciones de las palabras clave?\n- ¿Presenta el artículo características de una arquitectura basada en big data?\n- ¿Presenta las características de una arquitectura de software que incorpora big data para gestión energética?\n- ¿Presenta los requerimientos funcionales y no funcionales orientados al sector energético?\n- ¿Menciona limitaciones de diseños, modelos, marcos de trabajo o plataformas?\n- ¿En qué aspecto de la eficiencia energética se utiliza la arquitectura orientada a servicios?",
						Tables:       []TableBlock{},
						Figures:      []FigureBlock{},
						ExclusionDesign: &ExclusionFlowDesigner{
							Title:           "FIGURA 2. Resultados de la primera fase tras aplicar cada criterio de selección.",
							TotalIdentified: 5803,
							PreExclE1:       633,
							PreExclE2:       3615,
							PreExclE3:       1052,
							PreExclE4:       305,
							FullExclE2:      23,
							FullExclE3:      78,
							FullExclE4:      15,
							AccentColor:     "#2563eb",
						},
					},
				},
				Tables:  []TableBlock{},
				Figures: []FigureBlock{},
			},
			{
				ID:           "sec-4",
				Code:         "IV",
				Title:        "EJECUCIÓN DE LA REVISIÓN",
				GuidanceHint: "A. Primera Fase: Identificación, prefiltrado y revisión de texto completo. B. Segunda Fase: Revisión de referencias (Snowballing).",
				Body:         "El procedimiento de búsqueda se ejecutó en dos fases principales siguiendo el protocolo definido.",
				SubSections: []SubSection{
					{
						ID:           "sub-4a",
						Code:         "A.",
						Title:        "PRIMERA FASE: IDENTIFICACIÓN DE LAS FUENTES RELEVANTES",
						GuidanceHint: "Resume los conteos obtenidos en cada base de datos y las exclusiones E1–E4.",
						Body:         "Se aplicaron secuencialmente los criterios E1–E4 durante el prefiltrado de título/resumen y posteriormente sobre el texto completo, obteniendo 82 artículos relevantes.",
						Tables:       []TableBlock{},
						Figures:      []FigureBlock{},
					},
					{
						ID:           "sub-4b",
						Code:         "B.",
						Title:        "SEGUNDA FASE: REVISIÓN DE LAS REFERENCIAS (SNOWBALLING)",
						GuidanceHint: "Explica los estudios seminales añadidos mediante snowballing y completa las dos tablas para generar automáticamente la FIGURA 3.",
						Body:         "Se revisaron las referencias de los 82 estudios iniciales, incorporando 15 artículos adicionales de alto valor teórico para un total de 97 artículos analizados.",
						Tables:       []TableBlock{},
						Figures:      []FigureBlock{},
						SLRExecutionSummary: &SLRExecutionSummary{
							Title:       "FIGURA 3. Resumen de la ejecución de la SLR, mostrando el número de artículos obtenidos en cada fase.",
							AccentColor: "#2563eb",
							Rows: []SLRExecutionRow{
								{Database: "Scopus", SearchQuery: 1520, FilterExcluded: 1492, RelevantPapers: 28},
								{Database: "Google Scholar", SearchQuery: 1180, FilterExcluded: 1168, RelevantPapers: 12},
								{Database: "Web of Science", SearchQuery: 890, FilterExcluded: 876, RelevantPapers: 14},
								{Database: "ScienceDirect", SearchQuery: 760, FilterExcluded: 750, RelevantPapers: 10},
								{Database: "IEEE Xplore", SearchQuery: 640, FilterExcluded: 630, RelevantPapers: 10},
								{Database: "SpringerLink", SearchQuery: 483, FilterExcluded: 478, RelevantPapers: 5},
								{Database: "ACM Digital Lib", SearchQuery: 330, FilterExcluded: 327, RelevantPapers: 3},
							},
							ReferenceReview:     245,
							SecondPhaseRelevant: 15,
						},
					},
				},
				Tables:  []TableBlock{},
				Figures: []FigureBlock{},
			},
			{
				ID:           "sec-5",
				Code:         "V",
				Title:        "RESULTADOS",
				GuidanceHint: "Trabajos relevantes por año (gráfica de barras), por tipo de publicación (gráfica de pastel) y una subsección individual para cada pregunta definida en TABLA 2.",
				Body:         "Esta sección presenta los resultados bibliométricos por año y tipo de publicación, seguidos de las respuestas detalladas a cada pregunta de investigación definida en la Tabla 2.",
				SubSections: []SubSection{
					{
						ID:           "sub-5a",
						Code:         "A.",
						Title:        "TRABAJOS RELEVANTES POR AÑO",
						GuidanceHint: "Redacta el análisis temporal y edita la tabla de datos inferior para generar la gráfica de barras (en el documento final solo se muestra la gráfica).",
						Body:         "El análisis temporal evidencia un crecimiento sostenido en el número de publicaciones relevantes desde 2014, impulsado por la adopción de sensores IoT, plataformas de big data y arquitecturas orientadas a servicios para eficiencia energética en edificios.",
						Tables:       []TableBlock{},
						Figures:      []FigureBlock{},
						ChartBlock: &ChartBlock{
							Type:        "bar",
							TableTitle:  "Tabla de datos: Trabajos relevantes por año de publicación (no visible en el documento)",
							Title:       "FIGURA 3. Número de artículos relevantes por año de publicación.",
							LabelHeader: "Año",
							ValueHeader: "Número de artículos",
							AccentColor: "#2563eb",
							Items: []ChartDataItem{
								{Label: "2014", Value: 6},
								{Label: "2015", Value: 9},
								{Label: "2016", Value: 12},
								{Label: "2017", Value: 15},
								{Label: "2018", Value: 19},
								{Label: "2019", Value: 17},
								{Label: "2020", Value: 19},
							},
						},
					},
					{
						ID:           "sub-5b",
						Code:         "B.",
						Title:        "TRABAJOS RELEVANTES TIPO DE PUBLICACIÓN",
						GuidanceHint: "Describe la distribución por tipo de publicación y edita la tabla | Tipo de publicación | Total | para generar la gráfica de pastel (la tabla no se muestra en el documento).",
						Body:         "En cuanto al tipo de publicación, predominan los artículos publicados en revistas científicas indexadas, seguidos por actas de congresos internacionales y capítulos de libros especializados.",
						Tables:       []TableBlock{},
						Figures:      []FigureBlock{},
						ChartBlock: &ChartBlock{
							Type:        "pie",
							TableTitle:  "Tabla de datos: Trabajos relevantes por tipo de publicación (no visible en el documento)",
							Title:       "FIGURA 4. Distribución de artículos relevantes por tipo de publicación.",
							LabelHeader: "Tipo de publicación",
							ValueHeader: "Total",
							AccentColor: "#2563eb",
							Items: []ChartDataItem{
								{Label: "Revista científica", Value: 57},
								{Label: "Congreso internacional", Value: 24},
								{Label: "Libro / Capítulo", Value: 13},
								{Label: "Otros / Reportes", Value: 3},
							},
						},
					},
					{
						ID:           "sub-5-rq1",
						Code:         "C.",
						Title:        "RESPUESTA A RQ1",
						GuidanceHint: "RQ1: ¿Qué características representan mejor una arquitectura que permite la gestión y aplicación de big data a la gestión energética de edificios?",
						Body:         "Los estudios primarios destacan las 5V de Big Data (Volumen, Velocidad, Variedad, Valor y Veracidad) [4], [5], integradas mediante capas de ingesta en tiempo real, almacenamiento distribuido y analítica predictiva.",
						Tables:       []TableBlock{},
						Figures:      []FigureBlock{},
						RQCode:       "RQ1",
					},
					{
						ID:           "sub-5-rq2",
						Code:         "D.",
						Title:        "RESPUESTA A RQ2",
						GuidanceHint: "RQ2: ¿Cuáles son los requerimientos funcionales y no funcionales para los tipos de arquitecturas de software utilizados en la gestión energética de edificios?",
						Body:         "Se identificaron requerimientos funcionales (FR1–FR8: monitoreo, control, almacenamiento, analítica, alertas e interoperabilidad) y no funcionales (NFR1–NFR6), destacando Escalabilidad (76%) e Interoperabilidad (72%).",
						Tables:       []TableBlock{},
						Figures:      []FigureBlock{},
						RQCode:       "RQ2",
					},
					{
						ID:           "sub-5-rq3",
						Code:         "E.",
						Title:        "RESPUESTA A RQ3",
						GuidanceHint: "RQ3: ¿Qué implementaciones de arquitecturas de software orientadas a servicios se han desarrollado para la eficiencia energética de edificios?",
						Body:         "El 67% de los estudios implementa SOA mediante capas middleware y el 33% mediante servicios web REST/SOAP, emergiendo los microservicios (MSA) como evolución versátil y desacoplada [7].",
						Tables:       []TableBlock{},
						Figures:      []FigureBlock{},
						RQCode:       "RQ3",
					},
				},
				Tables:  []TableBlock{},
				Figures: []FigureBlock{},
			},
			{
				ID:           "sec-6",
				Code:         "VI",
				Title:        "DISCUSIÓN DE LOS HALLAZGOS DEL ESTADO DEL ARTE",
				GuidanceHint: "Una subsección de hallazgos por cada pregunta de TABLA 2 (A., B., C., ...) seguida de Amenazas a la Validez (1) Estrategia de búsqueda, 2) Selección de estudios, 3) Extracción de datos).",
				Body:         "Esta sección analiza críticamente los hallazgos del estado del arte para cada pregunta de investigación y discute las amenazas a la validez de la revisión sistemática.",
				SubSections: []SubSection{
					{
						ID:           "sub-6-rq1",
						Code:         "A.",
						Title:        "HALLAZGOS RELACIONADOS CON RQ1",
						GuidanceHint: "RQ1: ¿Qué características representan mejor una arquitectura que permite la gestión y aplicación de big data a la gestión energética de edificios?",
						Body:         "El análisis del estado del arte evidencia que la integración de big data en edificios inteligentes exige soportar de forma equilibrada las 5V (Volumen, Velocidad, Variedad, Valor y Veracidad) [4], [5], evitando arquitecturas monolíticas que limitan la escalabilidad.",
						Tables:       []TableBlock{},
						Figures:      []FigureBlock{},
						RQCode:       "RQ1",
					},
					{
						ID:           "sub-6-rq2",
						Code:         "B.",
						Title:        "HALLAZGOS RELACIONADOS CON RQ2",
						GuidanceHint: "RQ2: ¿Cuáles son los requerimientos funcionales y no funcionales para los tipos de arquitecturas de software utilizados en la gestión energética de edificios?",
						Body:         "Los requerimientos funcionales y no funcionales más críticos coinciden en la interoperabilidad multiprotocolo, la escalabilidad horizontal y la versatilidad para incorporar nuevos dispositivos IoT y módulos de analítica sin interrumpir la operación.",
						Tables:       []TableBlock{},
						Figures:      []FigureBlock{},
						RQCode:       "RQ2",
					},
					{
						ID:           "sub-6-rq3",
						Code:         "C.",
						Title:        "HALLAZGOS RELACIONADOS CON RQ3",
						GuidanceHint: "RQ3: ¿Qué implementaciones de arquitecturas de software orientadas a servicios se han desarrollado para la eficiencia energética de edificios?",
						Body:         "La convergencia entre arquitecturas orientadas a servicios (SOA) y microservicios (MSA) [7] resuelve la brecha de versatilidad identificada en la literatura, facilitando el despliegue independiente y la evolución modular de servicios energéticos.",
						Tables:       []TableBlock{},
						Figures:      []FigureBlock{},
						RQCode:       "RQ3",
					},
					{
						ID:           "sub-6-threats",
						Code:         "D.",
						Title:        "AMENAZAS A LA VALIDEZ",
						GuidanceHint: "Introduce las principales amenazas a la validez del estudio y cómo se mitigaron en las tres subsecciones siguientes.",
						Body:         "Con el fin de garantizar el rigor metodológico y la reproducibilidad de la revisión sistemática, se identificaron y mitigaron las posibles amenazas a la validez asociadas a la estrategia de búsqueda, la selección de estudios y la extracción de datos.",
						Tables:       []TableBlock{},
						Figures:      []FigureBlock{},
					},
					{
						ID:           "sub-6-threats-1",
						Code:         "1)",
						Title:        "ESTRATEGIA DE BÚSQUEDA",
						GuidanceHint: "Describe las posibles amenazas en palabras clave, cadena booleana y cobertura de bases de datos, junto con su mitigación.",
						Body:         "Para mitigar el riesgo de omitir estudios relevantes por variaciones terminológicas, la cadena de búsqueda se construyó a partir de sinónimos consolidados del estado del arte y se ejecutó en siete bases de datos científicas de alto impacto, complementada con snowballing.",
						Tables:       []TableBlock{},
						Figures:      []FigureBlock{},
					},
					{
						ID:           "sub-6-threats-2",
						Code:         "2)",
						Title:        "SELECCIÓN DE ESTUDIOS",
						GuidanceHint: "Describe cómo se mitigó el sesgo de selección (criterios E1–E4, revisión independiente por pares, índice Kappa de Cohen).",
						Body:         "Para reducir la subjetividad durante el prefiltrado y la lectura de texto completo, se aplicaron criterios de exclusión explícitos (E1–E4) evaluados de forma independiente por los revisores, midiendo la concordancia mediante el índice Kappa de Cohen y resolviendo discrepancias por consenso.",
						Tables:       []TableBlock{},
						Figures:      []FigureBlock{},
					},
					{
						ID:           "sub-6-threats-3",
						Code:         "3)",
						Title:        "EXTRACCIÓN DE DATOS",
						GuidanceHint: "Describe cómo se mitigaron errores o inconsistencias al extraer datos de los estudios primarios.",
						Body:         "Para prevenir sesgos e inconsistencias durante la extracción de datos, se utilizó un formulario estructurado alineado con las preguntas de investigación y se realizó una verificación cruzada entre los autores sobre los registros extraídos.",
						Tables:       []TableBlock{},
						Figures:      []FigureBlock{},
					},
				},
				Tables:  []TableBlock{},
				Figures: []FigureBlock{},
			},
			{
				ID:           "sec-7",
				Code:         "VII",
				Title:        "RECOMENDACIONES PARA FUTURAS LÍNEAS DE INVESTIGACIÓN",
				GuidanceHint: "Gestión de demanda con IA y alineación con normas ISO 50001 / UNE-EN 15251 / ASHRAE.",
				Body:         "- Integración de aprendizaje automático para anticipar picos de demanda energética.\n- Alineación con normativas internacionales (ISO 50001, UNE-EN 15251, ASHRAE).",
				SubSections:  []SubSection{},
				Tables:       []TableBlock{},
				Figures:      []FigureBlock{},
			},
			{
				ID:           "sec-8",
				Code:         "VIII",
				Title:        "CONCLUSIÓN Y TRABAJO FUTURO",
				GuidanceHint: "Sintetiza las contribuciones del estudio, el total de artículos analizados y la dirección futura.",
				Body:         "Esta revisión sistemática proporcionó una taxonomía estructurada de requerimientos funcionales y no funcionales para arquitecturas orientadas a servicios y microservicios en eficiencia energética de edificios [1].",
				SubSections:  []SubSection{},
				Tables:       []TableBlock{},
				Figures:      []FigureBlock{},
			},
			{
				ID:           "sec-9",
				Code:         "ANEXO",
				Title:        "TABLAS SUPLEMENTARIAS (TABLA S1)",
				GuidanceHint: "Matriz completa de hallazgos de la literatura (Año, Autores, Enfoque, Aplicación, Estilos, FR, NFR, Ref.).",
				Body:         "Resumen detallado de los estudios primarios incluidos en la síntesis.",
				SubSections:  []SubSection{},
				Tables:       []TableBlock{},
				Figures:      []FigureBlock{},
			},
			{
				ID:           "sec-10",
				Code:         "AGRADECIMIENTOS",
				Title:        "AGRADECIMIENTOS Y FINANCIACIÓN",
				GuidanceHint: "Reconoce becas doctorales, fondos I+D+I, universidades y grupos de investigación.",
				Body:         "Los autores agradecen el apoyo institucional y los fondos de investigación recibidos.",
				SubSections:  []SubSection{},
				Tables:       []TableBlock{},
				Figures:      []FigureBlock{},
			},
		},
	}
}

func (d *ScientificDocument) ComputeStats() DocumentStats {
	absWords := len(strings.Fields(d.AbstractText))
	totalWords := absWords + len(strings.Fields(d.Title))
	totalChars := len([]rune(d.AbstractText)) + len([]rune(d.Title))
	tables := 0
	figures := 0
	cites := 0

	for _, sec := range d.Sections {
		totalWords += len(strings.Fields(sec.Body))
		totalChars += len([]rune(sec.Body))
		tables += len(sec.Tables)
		figures += len(sec.Figures)
		cites += len(ExtractNumericCitations(sec.Body))
		for _, sub := range sec.SubSections {
			totalWords += len(strings.Fields(sub.Body))
			totalChars += len([]rune(sub.Body))
			tables += len(sub.Tables)
			figures += len(sub.Figures)
			cites += len(ExtractNumericCitations(sub.Body))
		}
	}

	return DocumentStats{
		TotalWords:      totalWords,
		TotalChars:      totalChars,
		AbstractWords:   absWords,
		TotalTables:     tables,
		TotalFigures:    figures,
		InlineCitations: cites,
	}
}

func (d *ScientificDocument) FindAndReplaceAll(needle, replacement string, caseSensitive bool) int {
	if needle == "" {
		return 0
	}
	count := 0
	var c int
	d.Title, c = replaceString(d.Title, needle, replacement, caseSensitive)
	count += c
	d.AbstractText, c = replaceString(d.AbstractText, needle, replacement, caseSensitive)
	count += c
	for i := range d.Sections {
		d.Sections[i].Body, c = replaceString(d.Sections[i].Body, needle, replacement, caseSensitive)
		count += c
		for j := range d.Sections[i].SubSections {
			d.Sections[i].SubSections[j].Body, c = replaceString(d.Sections[i].SubSections[j].Body, needle, replacement, caseSensitive)
			count += c
		}
	}
	return count
}

func replaceString(target, needle, replacement string, caseSensitive bool) (string, int) {
	if caseSensitive {
		c := strings.Count(target, needle)
		if c == 0 {
			return target, 0
		}
		return strings.ReplaceAll(target, needle, replacement), c
	}
	lowerTarget := strings.ToLower(target)
	lowerNeedle := strings.ToLower(needle)
	var b strings.Builder
	count := 0
	pos := 0
	for {
		idx := strings.Index(lowerTarget[pos:], lowerNeedle)
		if idx < 0 {
			b.WriteString(target[pos:])
			break
		}
		absIdx := pos + idx
		if absIdx+len(needle) > len(target) {
			b.WriteString(target[pos:])
			break
		}
		b.WriteString(target[pos:absIdx])
		b.WriteString(replacement)
		pos = absIdx + len(needle)
		count++
	}
	return b.String(), count
}

func ExtractNumericCitations(text string) []int {
	var found []int
	for i := 0; i < len(text); i++ {
		if text[i] == '[' {
			j := i + 1
			num := 0
			hasDigit := false
			for j < len(text) && text[j] >= '0' && text[j] <= '9' {
				hasDigit = true
				num = num*10 + int(text[j]-'0')
				j++
			}
			if hasDigit && j < len(text) && text[j] == ']' {
				found = append(found, num)
				i = j
			}
		}
	}
	return found
}

func FormatSectionHeader(sec ArticleSection) string {
	return fmt.Sprintf("%s. %s", sec.Code, sec.Title)
}

// NewDoctoralResearchTemplate crea una plantilla de Artículo de Investigación Original a nivel doctoral (IMRaD / IEEE Q1).
func NewDoctoralResearchTemplate() ScientificDocument {
	return ScientificDocument{
		Title:        "Título del Artículo de Investigación Original: Enfoque Propuesto y Validación Experimental",
		Journal:      "IEEE Transactions / Q1 Journal",
		DOI:          "10.1109/JOURNAL.2026.0000000",
		AbstractText: "El presente artículo aborda un problema abierto en la literatura mediante el diseño e implementación de una nueva metodología/arquitectura validada experimentalmente. Evaluamos el desempeño frente a los principales métodos del estado del arte sobre conjuntos de datos de referencia, demostrando mejoras estadísticamente significativas en precisión, eficiencia y escalabilidad.",
		Keywords: []string{
			"Investigación Original",
			"Diseño Experimental",
			"Arquitectura Propuesta",
			"Evaluación Cuantitativa",
			"Validación Estadística",
		},
		Authors: []AuthorInfo{
			{
				ID:              "auth-1",
				Name:            "Investigador Principal",
				Affiliation:     "Programa de Doctorado · Departamento de Ciencias de la Computación",
				Email:           "autor@universidad.edu",
				Orcid:           "0000-0000-0000-0000",
				IsCorresponding: true,
				Biography:       "Candidato a Doctor. Sus líneas de investigación abarcan diseño de sistemas inteligentes, experimentación reproducible e ingeniería de software.",
			},
		},
		Sections: []ArticleSection{
			{
				ID:           "res-1",
				Code:         "I",
				Title:        "INTRODUCCIÓN",
				GuidanceHint: "Presenta el contexto científico, la brecha de conocimiento, las hipótesis/objetivos y las contribuciones originales del artículo.",
				Body:         "En los últimos años el dominio estudiado ha cobrado gran relevancia debido a los retos de escalabilidad, precisión e interoperabilidad [1]. Sin embargo, las soluciones existentes presentan limitaciones críticas bajo escenarios reales [3].",
				SubSections: []SubSection{
					{
						ID:           "res-1a",
						Code:         "A.",
						Title:        "PLANTEAMIENTO DEL PROBLEMA Y BRECHA CIENTÍFICA",
						GuidanceHint: "Delimita con rigor el problema específico no resuelto en la literatura previa.",
						Body:         "A pesar de los avances reportados en [4] y [5], persiste la ausencia de un enfoque unificado capaz de operar con alta confiabilidad y bajo costo computacional.",
						Tables:       []TableBlock{},
						Figures:      []FigureBlock{},
					},
					{
						ID:           "res-1b",
						Code:         "B.",
						Title:        "HIPÓTESIS, OBJETIVOS Y CONTRIBUCIONES",
						GuidanceHint: "Enumera explícitamente la hipótesis de investigación y las 3–4 contribuciones verificables.",
						Body:         "**Hipótesis (H1):** La arquitectura propuesta mejora significativamente las métricas de desempeño respecto a los modelos base.\n\n**Contribuciones principales:**\n- Diseño formal del modelo/arquitectura propuesta.\n- Implementación reproducible y protocolo experimental riguroso.\n- Validación empírica con pruebas de significancia estadística.",
						Tables:       []TableBlock{},
						Figures:      []FigureBlock{},
					},
				},
				Tables:  []TableBlock{},
				Figures: []FigureBlock{},
			},
			{
				ID:           "res-2",
				Code:         "II",
				Title:        "MARCO TEÓRICO Y ESTADO DEL ARTE",
				GuidanceHint: "Sintetiza los fundamentos teóricos y contrasta críticamente los trabajos relacionados mediante una tabla comparativa.",
				Body:         "Esta sección revisa los fundamentos conceptuales y compara las propuestas más relevantes publicadas recientemente [1], [6].",
				SubSections: []SubSection{
					{
						ID:           "res-2a",
						Code:         "A.",
						Title:        "TRABAJOS RELACIONADOS Y COMPARATIVA",
						GuidanceHint: "Analiza enfoques previos citando referencias [#] y sintetiza las diferencias en la Tabla 1.",
						Body:         "En [3] se propuso una solución basada en servicios, mientras que en [7] se exploró un enfoque distribuido basado en microservicios. La Tabla 1 contrasta las características clave frente a nuestra propuesta.",
						Tables: []TableBlock{
							{
								ID:      "res-tbl-1",
								Caption: "TABLA 1. Comparativa crítica entre los trabajos del estado del arte y la propuesta.",
								Headers: []string{"Estudio", "Enfoque / Técnica", "Limitación Principal", "Ref."},
								Rows: [][]string{
									{"Chehri & Mouftah (2013)", "Arquitectura SOA", "Escalabilidad limitada", "[3]"},
									{"Marinakis & Doukas (2018)", "Analítica Big Data", "Alta complejidad de despliegue", "[5]"},
									{"Nuestra Propuesta", "Modelo Híbrido Optimizado", "Validado en entorno controlado y real", "Este trabajo"},
								},
							},
						},
						Figures: []FigureBlock{},
					},
				},
				Tables:  []TableBlock{},
				Figures: []FigureBlock{},
			},
			{
				ID:           "res-3",
				Code:         "III",
				Title:        "METODOLOGÍA Y DISEÑO EXPERIMENTAL",
				GuidanceHint: "Describe el diseño de la solución, variables, dataset, entorno experimental y métricas para garantizar reproducibilidad doctoral.",
				Body:         "El diseño metodológico se estructura en tres etapas: formulación del modelo, preparación de datos y protocolo de evaluación experimental.",
				SubSections: []SubSection{
					{
						ID:           "res-3a",
						Code:         "A.",
						Title:        "ARQUITECTURA / MODELO PROPUESTO",
						GuidanceHint: "Explica formalmente los componentes, algoritmos o ecuaciones de tu contribución (puedes vincular un diagrama Excalidraw).",
						Body:         "El sistema propuesto integra módulos desacoplados para ingesta, procesamiento y toma de decisiones en tiempo real.",
						Tables:       []TableBlock{},
						Figures: []FigureBlock{
							{
								ID:           "res-fig-1",
								Caption:      "FIGURA 1. Arquitectura general del modelo propuesto.",
								FilePath:     "diagramas/arquitectura_propuesta.excalidraw",
								IsExcalidraw: true,
							},
						},
					},
					{
						ID:           "res-3b",
						Code:         "B.",
						Title:        "CONJUNTO DE DATOS, VARIABLES Y CONFIGURACIÓN",
						GuidanceHint: "Detalla las fuentes de datos, partición entrenamiento/validación/prueba, hardware y parámetros.",
						Body:         "La Tabla 2 resume las características del conjunto de datos y las variables independientes/dependientes empleadas en los experimentos.",
						Tables: []TableBlock{
							{
								ID:      "res-tbl-2",
								Caption: "TABLA 2. Especificación del conjunto de datos y variables experimentales.",
								Headers: []string{"Componente", "Descripción", "Valor / Tamaño"},
								Rows: [][]string{
									{"Dataset principal", "Registros recopilados / Benchmark público", "N = 10,000 muestras"},
									{"Partición", "Validación cruzada estratificada (k-fold)", "k = 10"},
									{"Entorno", "Ubuntu 26.04 · Hardware de experimentación", "CPU/GPU dedicadas"},
								},
							},
						},
						Figures: []FigureBlock{},
					},
					{
						ID:           "res-3c",
						Code:         "C.",
						Title:        "MÉTRICAS DE EVALUACIÓN Y PRUEBAS ESTADÍSTICAS",
						GuidanceHint: "Define las métricas cuantitativas y las pruebas de hipótesis (Wilcoxon, ANOVA, t-test, intervalo de confianza).",
						Body:         "Para evaluar el desempeño se utilizaron precisión, F1-score, latencia media y consumo de recursos. La significancia estadística se verificó con α = 0.05.",
						Tables:       []TableBlock{},
						Figures:      []FigureBlock{},
					},
				},
				Tables:  []TableBlock{},
				Figures: []FigureBlock{},
			},
			{
				ID:           "res-4",
				Code:         "IV",
				Title:        "RESULTADOS EXPERIMENTALES",
				GuidanceHint: "Reporta de forma objetiva los resultados cuantitativos, tablas comparativas contra baselines y estudio de ablación.",
				Body:         "En esta sección se presentan los resultados obtenidos en los experimentos comparativos frente a los métodos de referencia.",
				SubSections: []SubSection{
					{
						ID:           "res-4a",
						Code:         "A.",
						Title:        "COMPARATIVA DE DESEMPEÑO VS. ESTADO DEL ARTE",
						GuidanceHint: "Incluye medias, desviaciones estándar y p-valores en la Tabla 3.",
						Body:         "Como se observa en la Tabla 3, el enfoque propuesto supera a los baselines evaluados con significancia estadística (p < 0.01).",
						Tables: []TableBlock{
							{
								ID:      "res-tbl-3",
								Caption: "TABLA 3. Resultados experimentales comparativos (media ± desviación estándar).",
								Headers: []string{"Método", "Precisión (%)", "Latencia (ms)", "p-valor"},
								Rows: [][]string{
									{"Baseline 1 [3]", "84.2 ± 1.3", "48.5", "—"},
									{"Baseline 2 [5]", "88.7 ± 1.1", "39.2", "—"},
									{"Propuesta Doctoral", "94.6 ± 0.6", "21.4", "< 0.01"},
								},
							},
						},
						Figures: []FigureBlock{},
					},
					{
						ID:           "res-4b",
						Code:         "B.",
						Title:        "ESTUDIO DE ABLACIÓN",
						GuidanceHint: "Evalúa el aporte individual de cada componente del modelo propuesto.",
						Body:         "Al desactivar individualmente los módulos de optimización se observó una caída de entre 3.1% y 5.4% en el desempeño global, confirmando su contribución.",
						Tables:       []TableBlock{},
						Figures:      []FigureBlock{},
					},
				},
				Tables:  []TableBlock{},
				Figures: []FigureBlock{},
			},
			{
				ID:           "res-5",
				Code:         "V",
				Title:        "DISCUSIÓN Y AMENAZAS A LA VALIDEZ",
				GuidanceHint: "Interpreta el porqué de los resultados, implicaciones prácticas y amenazas a la validez (interna, externa, constructo y conclusión).",
				Body:         "Los resultados confirman la hipótesis H1 y evidencian la viabilidad de la arquitectura en entornos de producción.",
				SubSections: []SubSection{
					{
						ID:           "res-5a",
						Code:         "A.",
						Title:        "LIMITACIONES Y AMENAZAS A LA VALIDEZ",
						GuidanceHint: "Discute honestamente los límites de generalización y cómo fueron mitigados.",
						Body:         "- **Validez interna:** controlada mediante semillas aleatorias fijas y validación cruzada.\n- **Validez externa:** requiere validación adicional en dominios heterogéneos.\n- **Validez de constructo:** uso de métricas estándar de la comunidad científica.",
						Tables:       []TableBlock{},
						Figures:      []FigureBlock{},
					},
				},
				Tables:  []TableBlock{},
				Figures: []FigureBlock{},
			},
			{
				ID:           "res-6",
				Code:         "VI",
				Title:        "CONCLUSIONES Y TRABAJO FUTURO",
				GuidanceHint: "Resume los hallazgos clave, el cumplimiento de los objetivos y las futuras líneas de investigación.",
				Body:         "Se diseñó, implementó y validó una nueva propuesta de nivel doctoral que mejora sustancialmente los resultados del estado del arte. Como trabajo futuro se explorará el despliegue federado y la adaptación en tiempo real.",
				SubSections:  []SubSection{},
				Tables:       []TableBlock{},
				Figures:      []FigureBlock{},
			},
			{
				ID:           "res-7",
				Code:         "AGRADECIMIENTOS",
				Title:        "AGRADECIMIENTOS, ÉTICA Y DISPONIBILIDAD DE DATOS",
				GuidanceHint: "Declara financiación, comité de ética (si aplica) y enlace al repositorio de código/datos para reproducibilidad.",
				Body:         "Los autores agradecen el financiamiento institucional. El código y los datos anonimizados estarán disponibles para fines de reproducibilidad académica.",
				SubSections:  []SubSection{},
				Tables:       []TableBlock{},
				Figures:      []FigureBlock{},
			},
		},
	}
}
