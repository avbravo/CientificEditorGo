package refs

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

func ImportBibTeX(raw string) []ReferenceEntry {
	var out []ReferenceEntry
	rest := raw
	idx := 0
	for {
		at := strings.IndexByte(rest, '@')
		if at < 0 {
			break
		}
		rest = rest[at+1:]
		open := strings.IndexByte(rest, '{')
		if open < 0 {
			break
		}
		entryType := strings.ToLower(strings.TrimSpace(rest[:open]))
		body := rest[open+1:]
		depth := 1
		end := -1
		for i := 0; i < len(body); i++ {
			if body[i] == '{' {
				depth++
			} else if body[i] == '}' {
				depth--
				if depth == 0 {
					end = i
					break
				}
			}
		}
		if end < 0 {
			break
		}
		block := body[:end]
		rest = body[end+1:]
		if entryType == "comment" || entryType == "preamble" || entryType == "string" {
			continue
		}
		comma := strings.IndexByte(block, ',')
		if comma < 0 {
			continue
		}
		idx++
		entry := ReferenceEntry{
			ID:        fmt.Sprintf("bib-%d-%d", time.Now().UnixNano(), idx),
			CiteKey:   strings.TrimSpace(block[:comma]),
			EntryType: entryType,
		}
		for k, v := range parseBibFields(block[comma+1:]) {
			switch k {
			case "title":
				entry.Title = v
			case "author":
				for _, a := range strings.Split(v, " and ") {
					if s := strings.TrimSpace(a); s != "" {
						entry.Authors = append(entry.Authors, s)
					}
				}
			case "year":
				entry.Year = v
			case "journal", "booktitle", "publisher":
				if entry.Venue == "" {
					entry.Venue = v
				}
			case "volume":
				entry.Volume = v
			case "number":
				entry.Issue = v
			case "pages":
				entry.Pages = strings.ReplaceAll(v, "--", "-")
			case "doi":
				entry.DOI = v
			case "url":
				entry.URL = v
			case "keywords":
				for _, kw := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ';' }) {
					if s := strings.TrimSpace(kw); s != "" {
						entry.Keywords = append(entry.Keywords, s)
					}
				}
			}
		}
		if entry.Title != "" {
			out = append(out, entry)
		}
	}
	return out
}

func parseBibFields(raw string) map[string]string {
	res := map[string]string{}
	i := 0
	n := len(raw)
	for i < n {
		for i < n && (raw[i] == ' ' || raw[i] == '\t' || raw[i] == '\n' || raw[i] == '\r' || raw[i] == ',') {
			i++
		}
		ks := i
		for i < n && raw[i] != '=' && raw[i] != ',' {
			i++
		}
		if i >= n || raw[i] != '=' {
			break
		}
		key := strings.ToLower(strings.TrimSpace(raw[ks:i]))
		i++
		for i < n && (raw[i] == ' ' || raw[i] == '\t' || raw[i] == '\n' || raw[i] == '\r') {
			i++
		}
		if i >= n {
			break
		}
		var val string
		if raw[i] == '{' {
			i++
			vs := i
			depth := 1
			for i < n && depth > 0 {
				if raw[i] == '{' {
					depth++
				} else if raw[i] == '}' {
					depth--
				}
				if depth > 0 {
					i++
				}
			}
			val = raw[vs:i]
			if i < n {
				i++
			}
		} else if raw[i] == '"' {
			i++
			vs := i
			for i < n && raw[i] != '"' {
				i++
			}
			val = raw[vs:i]
			if i < n {
				i++
			}
		} else {
			vs := i
			for i < n && raw[i] != ',' && raw[i] != '\n' {
				i++
			}
			val = raw[vs:i]
		}
		res[key] = strings.Join(strings.Fields(val), " ")
	}
	return res
}

func ImportRIS(raw string) []ReferenceEntry {
	var out []ReferenceEntry
	var cur *ReferenceEntry
	sp, ep := "", ""
	for _, line := range strings.Split(raw, "\n") {
		t := strings.TrimSpace(line)
		if len(t) < 5 || t[2:5] != "  -" {
			continue
		}
		tag := t[0:2]
		val := ""
		if len(t) > 5 {
			val = strings.TrimSpace(t[5:])
		}
		switch tag {
		case "TY":
			sp, ep = "", ""
			cur = &ReferenceEntry{
				ID:        fmt.Sprintf("ris-%d-%d", time.Now().UnixNano(), len(out)+1),
				CiteKey:   fmt.Sprintf("ris_%d", len(out)+1),
				EntryType: strings.ToLower(val),
			}
		case "TI", "T1":
			if cur != nil {
				cur.Title = val
			}
		case "AU", "A1":
			if cur != nil {
				cur.Authors = append(cur.Authors, val)
			}
		case "PY", "Y1":
			if cur != nil && len(val) >= 4 {
				cur.Year = val[:4]
			}
		case "JO", "JF", "T2":
			if cur != nil && cur.Venue == "" {
				cur.Venue = val
			}
		case "VL":
			if cur != nil {
				cur.Volume = val
			}
		case "IS":
			if cur != nil {
				cur.Issue = val
			}
		case "SP":
			sp = val
		case "EP":
			ep = val
		case "DO":
			if cur != nil {
				cur.DOI = val
			}
		case "UR":
			if cur != nil {
				cur.URL = val
			}
		case "KW":
			if cur != nil && val != "" {
				cur.Keywords = append(cur.Keywords, val)
			}
		case "ER":
			if cur != nil && cur.Title != "" {
				if sp != "" {
					if ep != "" {
						cur.Pages = sp + "-" + ep
					} else {
						cur.Pages = sp
					}
				}
				out = append(out, *cur)
			}
			cur = nil
		}
	}
	return out
}

func ImportCSV(raw string) ([]ReferenceEntry, error) {
	r := csv.NewReader(strings.NewReader(raw))
	r.FieldsPerRecord = -1
	rows, err := r.ReadAll()
	if err != nil || len(rows) < 2 {
		return nil, fmt.Errorf("CSV vacío o inválido")
	}
	headers := make([]string, len(rows[0]))
	for i, h := range rows[0] {
		headers[i] = strings.ToLower(strings.TrimSpace(h))
	}
	findCol := func(names ...string) int {
		for i, h := range headers {
			for _, n := range names {
				if h == n || strings.Contains(h, n) {
					return i
				}
			}
		}
		return -1
	}
	iTitle := findCol("title", "document title", "título")
	iAuthors := findCol("authors", "author", "autores")
	iYear := findCol("year", "publication year", "año")
	iVenue := findCol("source title", "publication title", "journal", "venue", "revista")
	iDOI := findCol("doi")
	iKw := findCol("author keywords", "keywords", "palabras clave")

	get := func(row []string, idx int) string {
		if idx < 0 || idx >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[idx])
	}

	var out []ReferenceEntry
	for idx, row := range rows[1:] {
		title := get(row, iTitle)
		if title == "" {
			continue
		}
		var authors []string
		for _, a := range strings.FieldsFunc(get(row, iAuthors), func(r rune) bool { return r == ';' || r == ',' }) {
			if s := strings.TrimSpace(a); s != "" {
				authors = append(authors, s)
			}
		}
		var kws []string
		for _, k := range strings.FieldsFunc(get(row, iKw), func(r rune) bool { return r == ';' || r == ',' }) {
			if s := strings.TrimSpace(k); s != "" {
				kws = append(kws, s)
			}
		}
		out = append(out, ReferenceEntry{
			ID:        fmt.Sprintf("csv-%d-%d", time.Now().UnixNano(), idx+1),
			CiteKey:   fmt.Sprintf("csv_%d", idx+1),
			EntryType: "article",
			Title:     title,
			Authors:   authors,
			Year:      get(row, iYear),
			Venue:     get(row, iVenue),
			DOI:       get(row, iDOI),
			Keywords:  kws,
		})
	}
	return out, nil
}

func ImportZoteroJSON(raw string) ([]ReferenceEntry, error) {
	var items []map[string]any
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		return nil, fmt.Errorf("JSON de Zotero inválido: %w", err)
	}
	str := func(m map[string]any, keys ...string) string {
		for _, k := range keys {
			if v, ok := m[k].(string); ok && strings.TrimSpace(v) != "" {
				return strings.TrimSpace(v)
			}
		}
		return ""
	}
	var out []ReferenceEntry
	for idx, item := range items {
		data := item
		if inner, ok := item["data"].(map[string]any); ok {
			data = inner
		}
		title := str(data, "title")
		if title == "" {
			continue
		}
		var authors []string
		if creators, ok := data["creators"].([]any); ok {
			for _, c := range creators {
				if cm, ok := c.(map[string]any); ok {
					full := strings.TrimSpace(str(cm, "firstName") + " " + str(cm, "lastName"))
					if full != "" {
						authors = append(authors, full)
					}
				}
			}
		}
		year := ""
		if d := str(data, "date"); len(d) >= 4 {
			for i := 0; i+4 <= len(d); i++ {
				if d[i] >= '1' && d[i] <= '2' && d[i+1] >= '0' && d[i+1] <= '9' {
					year = d[i : i+4]
					break
				}
			}
		}
		var kws []string
		if tags, ok := data["tags"].([]any); ok {
			for _, t := range tags {
				if tm, ok := t.(map[string]any); ok {
					if tg := str(tm, "tag"); tg != "" {
						kws = append(kws, tg)
					}
				}
			}
		}
		out = append(out, ReferenceEntry{
			ID:        fmt.Sprintf("zot-%d-%d", time.Now().UnixNano(), idx+1),
			CiteKey:   fmt.Sprintf("zotero_%d", idx+1),
			EntryType: str(data, "itemType", "type"),
			Title:     title,
			Authors:   authors,
			Year:      year,
			Venue:     str(data, "publicationTitle", "container-title"),
			Volume:    str(data, "volume"),
			Issue:     str(data, "issue"),
			Pages:     str(data, "pages", "page"),
			DOI:       str(data, "DOI", "doi"),
			URL:       str(data, "url", "URL"),
			Keywords:  kws,
		})
	}
	return out, nil
}

func FetchZoteroWebAPI(userID, apiKey string) ([]ReferenceEntry, error) {
	url := fmt.Sprintf("https://api.zotero.org/users/%s/items?format=json&limit=50", strings.TrimSpace(userID))
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Zotero-API-Version", "3")
	if strings.TrimSpace(apiKey) != "" {
		req.Header.Set("Zotero-API-Key", strings.TrimSpace(apiKey))
	}
	client := &http.Client{Timeout: 20 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("Zotero API HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return ImportZoteroJSON(string(body))
}
