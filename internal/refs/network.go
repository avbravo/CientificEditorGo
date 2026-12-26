package refs

import (
	"fmt"
	"math"
	"strings"
)

type GraphNode struct {
	RefIndex int     `json:"refIndex"`
	Label    string  `json:"label"`
	Title    string  `json:"title"`
	Year     string  `json:"year"`
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Cluster  int     `json:"cluster"`
	Degree   int     `json:"degree"`
}

type GraphEdge struct {
	From        int      `json:"from"`
	To          int      `json:"to"`
	Weight      float64  `json:"weight"`
	SharedTerms []string `json:"sharedTerms"`
}

type CitationNeuralNetwork struct {
	Nodes []GraphNode `json:"nodes"`
	Edges []GraphEdge `json:"edges"`
}

func BuildNeuralNetwork(entries []ReferenceEntry) CitationNeuralNetwork {
	n := len(entries)
	nodes := make([]GraphNode, n)
	radius := 210.0
	for i, r := range entries {
		angle := (float64(i) / math.Max(1, float64(n))) * 2.0 * math.Pi
		nodes[i] = GraphNode{
			RefIndex: i,
			Label:    fmt.Sprintf("%s (%s)", r.FirstAuthorSurname(), r.Year),
			Title:    r.Title,
			Year:     r.Year,
			X:        math.Cos(angle) * radius,
			Y:        math.Sin(angle) * radius,
			Cluster:  assignCluster(r),
		}
	}

	tokenSets := make([]map[string]bool, n)
	authorSets := make([]map[string]bool, n)
	for i, r := range entries {
		tokenSets[i] = semanticTokens(r)
		as := map[string]bool{}
		for _, a := range r.Authors {
			as[strings.ToLower(a)] = true
		}
		authorSets[i] = as
	}

	var edges []GraphEdge
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			var shared []string
			union := len(tokenSets[i])
			for tok := range tokenSets[j] {
				if tokenSets[i][tok] {
					shared = append(shared, tok)
				} else {
					union++
				}
			}
			sharedAuthors := 0
			for a := range authorSets[i] {
				if authorSets[j][a] {
					sharedAuthors++
				}
			}
			sameVenue := entries[i].Venue != "" && strings.EqualFold(entries[i].Venue, entries[j].Venue)

			w := float64(len(shared)) / math.Max(1, float64(union))
			if sharedAuthors > 0 {
				w += 0.35
				shared = append(shared, fmt.Sprintf("coautoría (%d)", sharedAuthors))
			}
			if sameVenue {
				w += 0.20
				shared = append(shared, entries[i].Venue)
			}
			if w >= 0.12 {
				if w > 1.0 {
					w = 1.0
				}
				nodes[i].Degree++
				nodes[j].Degree++
				if len(shared) > 4 {
					shared = shared[:4]
				}
				edges = append(edges, GraphEdge{From: i, To: j, Weight: w, SharedTerms: shared})
			}
		}
	}

	return CitationNeuralNetwork{Nodes: nodes, Edges: edges}
}

func assignCluster(r ReferenceEntry) int {
	txt := strings.ToLower(r.Title + " " + strings.Join(r.Keywords, " "))
	switch {
	case strings.Contains(txt, "big data") || strings.Contains(txt, "analytics"):
		return 0
	case strings.Contains(txt, "soa") || strings.Contains(txt, "service") || strings.Contains(txt, "microservice"):
		return 1
	case strings.Contains(txt, "systematic") || strings.Contains(txt, "slr") || strings.Contains(txt, "prisma"):
		return 2
	default:
		return 3
	}
}

func semanticTokens(r ReferenceEntry) map[string]bool {
	stop := map[string]bool{
		"the": true, "and": true, "for": true, "with": true, "from": true,
		"based": true, "using": true, "into": true, "para": true, "sobre": true,
		"towards": true, "review": true, "study": true, "analysis": true,
	}
	res := map[string]bool{}
	for _, kw := range r.Keywords {
		k := strings.ToLower(strings.TrimSpace(kw))
		if len(k) >= 3 {
			res[k] = true
		}
	}
	for _, w := range strings.FieldsFunc(r.Title, func(c rune) bool { return !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) }) {
		lw := strings.ToLower(w)
		if len(lw) >= 4 && !stop[lw] {
			res[lw] = true
		}
	}
	return res
}
