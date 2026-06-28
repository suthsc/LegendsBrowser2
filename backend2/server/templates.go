package server

import (
	"embed"
	"fmt"
	"html/template"
	"strings"

	"github.com/robertjanetzko/LegendsBrowser2/backend2/events"
	"github.com/robertjanetzko/LegendsBrowser2/backend2/index"
)

//go:embed all:templates
var templateFS embed.FS

func (srv *DfServer) loadTemplates() error {
	funcMap := template.FuncMap{
		"hfName": func(idx *index.WorldIndex, id int) string {
			if s, ok := idx.Hf[id]; ok {
				return s.Name
			}
			return fmt.Sprintf("HF #%d", id)
		},
		"siteName": func(idx *index.WorldIndex, id int) string {
			if s, ok := idx.Site[id]; ok {
				return s.Name
			}
			return fmt.Sprintf("Site #%d", id)
		},
		"entityName": func(idx *index.WorldIndex, id int) string {
			if s, ok := idx.Entity[id]; ok {
				return s.Name
			}
			return fmt.Sprintf("Entity #%d", id)
		},
		"regionName": func(idx *index.WorldIndex, id int) string {
			if s, ok := idx.Region[id]; ok {
				return s.Name
			}
			return fmt.Sprintf("Region #%d", id)
		},
		"hfLink": func(idx *index.WorldIndex, id int) template.HTML {
			name := "Unknown"
			if s, ok := idx.Hf[id]; ok {
				name = s.Name
			}
			return template.HTML(fmt.Sprintf(`<a href="/hf/%d">%s</a>`, id, template.HTMLEscapeString(name)))
		},
		"siteLink": func(idx *index.WorldIndex, id int) template.HTML {
			name := "Unknown"
			if s, ok := idx.Site[id]; ok {
				name = s.Name
			}
			return template.HTML(fmt.Sprintf(`<a href="/site/%d">%s</a>`, id, template.HTMLEscapeString(name)))
		},
		"entityLink": func(idx *index.WorldIndex, id int) template.HTML {
			name := "Unknown"
			if s, ok := idx.Entity[id]; ok {
				name = s.Name
			}
			return template.HTML(fmt.Sprintf(`<a href="/entity/%d">%s</a>`, id, template.HTMLEscapeString(name)))
		},
		"eventLink": func(id int, label string) template.HTML {
			return template.HTML(fmt.Sprintf(`<a href="/event/%d">%s</a>`, id, template.HTMLEscapeString(label)))
		},
		"titleCase": func(s string) string {
			return strings.Title(strings.ReplaceAll(s, "_", " "))
		},
		"renderEvent": func(nodes map[string]string, idx *index.WorldIndex) template.HTML {
			return events.Render(nodes, idx)
		},
	}

	tmpl, err := template.New("").Funcs(funcMap).ParseFS(templateFS, "templates/*.html")
	if err != nil {
		return err
	}
	srv.templates = tmpl
	return nil
}
