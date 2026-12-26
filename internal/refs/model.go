package refs

import (
	"fmt"
	"strings"
)

type CitationStyle string

const (
	StyleIEEE         CitationStyle = "IEEE"
	StyleAPA7         CitationStyle = "APA 7"
	StyleVancouver    CitationStyle = "Vancouver"
	StyleChicago      CitationStyle = "Chicago"
	StyleACM          CitationStyle = "ACM"
	StyleSpringerLNCS CitationStyle = "Springer LNCS"
)

type ReferenceEntry struct {
	ID        string   `json:"id"`
	CiteKey   string   `json:"citeKey"`
	EntryType string   `json:"entryType"`
	Title     string   `json:"title"`
	Authors   []string `json:"authors"`
	Year      string   `json:"year"`
	Venue     string   `json:"venue"`
	Volume    string   `json:"volume"`
	Issue     string   `json:"issue"`
	Pages     string   `json:"pages"`
	DOI       string   `json:"doi"`
	URL       string   `json:"url"`
	Keywords  []string `json:"keywords"`
	PDFFile   string   `json:"pdfFile,omitempty"`
}

func (r ReferenceEntry) FirstAuthorSurname() string {
	if len(r.Authors) == 0 {
		return "Anon"
	}
	a := r.Authors[0]
	if idx := strings.Index(a, ","); idx >= 0 {
		return strings.TrimSpace(a[:idx])
	}
	parts := strings.Fields(a)
	if len(parts) == 0 {
		return "Anon"
	}
	return parts[len(parts)-1]
}

func (r ReferenceEntry) FormatInline(index int, style CitationStyle) string {
	switch style {
	case StyleVancouver:
		return fmt.Sprintf("(%d)", index)
	case StyleAPA7, StyleChicago:
		s := r.FirstAuthorSurname()
		if len(r.Authors) > 2 {
			return fmt.Sprintf("(%s et al., %s)", s, r.Year)
		}
		return fmt.Sprintf("(%s, %s)", s, r.Year)
	default:
		return fmt.Sprintf("[%d]", index)
	}
}

func (r ReferenceEntry) FormatBibliography(index int, style CitationStyle) string {
	authors := "Autor desconocido"
	if len(r.Authors) > 0 {
		authors = strings.Join(r.Authors, ", ")
	}
	vol := ""
	if r.Volume != "" {
		if r.Issue != "" {
			vol = fmt.Sprintf(", vol. %s, no. %s", r.Volume, r.Issue)
		} else {
			vol = fmt.Sprintf(", vol. %s", r.Volume)
		}
	}
	pages := ""
	if r.Pages != "" {
		pages = fmt.Sprintf(", pp. %s", r.Pages)
	}
	doi := ""
	if r.DOI != "" {
		doi = fmt.Sprintf(" doi: %s.", r.DOI)
	}

	switch style {
	case StyleAPA7:
		return fmt.Sprintf("%s (%s). %s. *%s*%s%s.%s", authors, r.Year, r.Title, r.Venue, vol, pages, doi)
	case StyleVancouver:
		p := ""
		if r.Pages != "" {
			p = ":" + r.Pages
		}
		return fmt.Sprintf("%d. %s. %s. %s. %s;%s%s.%s", index, authors, r.Title, r.Venue, r.Year, r.Volume, p, doi)
	case StyleChicago:
		return fmt.Sprintf("%s. \"%s\". *%s*%s (%s)%s.%s", authors, r.Title, r.Venue, vol, r.Year, pages, doi)
	case StyleACM:
		return fmt.Sprintf("[%d] %s. %s. %s. *%s*%s%s.%s", index, authors, r.Year, r.Title, r.Venue, vol, pages, doi)
	case StyleSpringerLNCS:
		return fmt.Sprintf("%d. %s: %s. %s%s%s (%s).%s", index, authors, r.Title, r.Venue, vol, pages, r.Year, doi)
	default:
		return fmt.Sprintf("[%d] %s, \"%s\", %s%s%s, %s.%s", index, authors, r.Title, r.Venue, vol, pages, r.Year, doi)
	}
}

func DefaultSampleReferences() []ReferenceEntry {
	return []ReferenceEntry{
		{
			ID: "ref-1", CiteKey: "mendoza2021soa", EntryType: "article",
			Title:   "Towards a Service-Oriented Architecture for Building Energy Efficiency: A Systematic Review",
			Authors: []string{"L. Mendoza-Pitti", "H. Calderón-Gómez", "M. Vargas-Lombardo", "J. M. Gómez-Pulido"},
			Year: "2021", Venue: "IEEE Access", Volume: "9", Issue: "1", Pages: "1-24", DOI: "10.1109/ACCESS.2021.3000001",
			Keywords: []string{"SOA", "Big Data", "Building Energy Efficiency", "SLR"},
		},
		{
			ID: "ref-2", CiteKey: "kitchenham2004slr", EntryType: "article",
			Title:   "Procedures for Performing Systematic Reviews",
			Authors: []string{"B. Kitchenham"},
			Year: "2004", Venue: "Keele University Technical Report", Volume: "33", Pages: "1-26",
			Keywords: []string{"SLR", "Methodology", "Software Engineering"},
		},
		{
			ID: "ref-3", CiteKey: "chehri2013soa", EntryType: "inproceedings",
			Title:   "Service-oriented architecture for smart building energy management",
			Authors: []string{"A. Chehri", "H. T. Mouftah"},
			Year: "2013", Venue: "IEEE ICC", Pages: "4099-4103", DOI: "10.1109/ICC.2013.6655203",
			Keywords: []string{"SOA", "Smart Building", "Energy Management", "Interoperability"},
		},
		{
			ID: "ref-4", CiteKey: "zhou2016bigdata", EntryType: "article",
			Title:   "Big data driven smart energy management: From big data to big insights",
			Authors: []string{"K. Zhou", "C. Fu", "S. Yang"},
			Year: "2016", Venue: "Renewable and Sustainable Energy Reviews", Volume: "56", Pages: "215-225", DOI: "10.1016/j.rser.2015.11.050",
			Keywords: []string{"Big Data", "Smart Energy", "Energy Management"},
		},
		{
			ID: "ref-5", CiteKey: "marinakis2018bigdata", EntryType: "article",
			Title:   "From big data to smart energy services: An application for intelligent energy management",
			Authors: []string{"V. Marinakis", "H. Doukas"},
			Year: "2018", Venue: "Future Generation Computer Systems", Volume: "110", Pages: "572-586", DOI: "10.1016/j.future.2018.04.062",
			Keywords: []string{"Big Data", "Smart Energy", "Interoperability", "Scalability"},
		},
		{
			ID: "ref-6", CiteKey: "papazoglou2007soa", EntryType: "article",
			Title:   "Service oriented architectures: approaches, technologies and research issues",
			Authors: []string{"M. P. Papazoglou", "W.-J. van den Heuvel"},
			Year: "2007", Venue: "The VLDB Journal", Volume: "16", Issue: "3", Pages: "389-415", DOI: "10.1007/s00778-007-0044-3",
			Keywords: []string{"SOA", "Software Architecture", "Interoperability"},
		},
		{
			ID: "ref-7", CiteKey: "calderon2020msa", EntryType: "article",
			Title:   "Telemonitoring System for Infectious Disease Prediction Based on a Novel Microservice Architecture",
			Authors: []string{"H. Calderón-Gómez", "L. Mendoza-Pitti", "M. Vargas-Lombardo"},
			Year: "2020", Venue: "IEEE Access", Volume: "8", Pages: "118340-118354", DOI: "10.1109/ACCESS.2020.3005638",
			Keywords: []string{"Microservices", "SOA", "Software Architecture", "Scalability"},
		},
	}
}
