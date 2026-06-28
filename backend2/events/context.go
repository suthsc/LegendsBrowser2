package events

import (
	"fmt"
	"html/template"
	"strconv"
	"strings"

	"github.com/robertjanetzko/LegendsBrowser2/backend2/index"
)

type Context struct {
	Idx *index.WorldIndex
}

func NewContext(idx *index.WorldIndex) *Context {
	return &Context{Idx: idx}
}

// intNode parses a map entry as int, returning -1 if missing or non-numeric.
func intNode(n map[string]string, key string) int {
	if v, ok := n[key]; ok && v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return -1
}

// ifStr is a ternary: returns a if cond, else b.
func ifStr(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
}

func ifHTML(cond bool, a, b template.HTML) template.HTML {
	if cond {
		return a
	}
	return b
}

// capitalize uppercases the first rune.
func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func (c *Context) hf(id int) string {
	if id == -1 {
		return "an unknown figure"
	}
	if s, ok := c.Idx.Hf[id]; ok {
		name := s.Name
		if name == "" {
			name = fmt.Sprintf("HF #%d", id)
		}
		return fmt.Sprintf(`<a class="hf" href="/hf/%d">%s</a>`, id, template.HTMLEscapeString(name))
	}
	return fmt.Sprintf("HF #%d", id)
}

func (c *Context) entity(id int) string {
	if id == -1 {
		return "an unknown entity"
	}
	if s, ok := c.Idx.Entity[id]; ok {
		name := s.Name
		if name == "" {
			name = fmt.Sprintf("Entity #%d", id)
		}
		return fmt.Sprintf(`<a class="entity" href="/entity/%d">%s</a>`, id, template.HTMLEscapeString(name))
	}
	return fmt.Sprintf("Entity #%d", id)
}

func (c *Context) site(id int, prefix string) string {
	if id == -1 {
		return ""
	}
	if s, ok := c.Idx.Site[id]; ok {
		name := s.Name
		if name == "" {
			name = fmt.Sprintf("Site #%d", id)
		}
		link := fmt.Sprintf(`<a class="site" href="/site/%d">%s</a>`, id, template.HTMLEscapeString(name))
		if prefix != "" {
			return prefix + " " + link
		}
		return link
	}
	return fmt.Sprintf("Site #%d", id)
}

func (c *Context) region(id int) string {
	if id == -1 {
		return "an unknown region"
	}
	if s, ok := c.Idx.Region[id]; ok {
		name := s.Name
		if name == "" {
			name = fmt.Sprintf("Region #%d", id)
		}
		return fmt.Sprintf(`<a class="region" href="/region/%d">%s</a>`, id, template.HTMLEscapeString(name))
	}
	return fmt.Sprintf("Region #%d", id)
}

func (c *Context) writtenContent(id int) string {
	if id == -1 {
		return "a written work"
	}
	if name, ok := c.Idx.WrittenContentName[id]; ok && name != "" {
		return fmt.Sprintf(`<a class="writtencontent" href="/writtencontent/%d">%s</a>`, id, template.HTMLEscapeString(name))
	}
	return fmt.Sprintf("written work #%d", id)
}

func (c *Context) artifact(id int) string {
	if id == -1 {
		return "an unknown artifact"
	}
	if s, ok := c.Idx.Artifact[id]; ok && s.Name != "" {
		return fmt.Sprintf(`<a class="artifact" href="/artifact/%d">%s</a>`, id, template.HTMLEscapeString(s.Name))
	}
	return fmt.Sprintf("artifact #%d", id)
}

// siteCiv mirrors backend/model/context.go's siteCiv.
func (c *Context) siteCiv(siteCivId, civId int) string {
	if siteCivId == civId {
		return c.entity(civId)
	}
	a := ifStr(siteCivId != -1, c.entity(siteCivId), "")
	sep := ifStr(civId != -1 && siteCivId != -1, " of ", "")
	b := ifStr(civId != -1, c.entity(civId), "")
	return a + sep + b
}

// location returns a site or region reference with prefixes, or empty string.
func (c *Context) location(siteId int, sitePrefix string, regionId int, regionPrefix string) string {
	if siteId != -1 {
		return c.site(siteId, sitePrefix)
	}
	if regionId != -1 {
		return regionPrefix + " " + c.region(regionId)
	}
	return ""
}

// identityDesc returns a quoted description of a false identity, e.g.
// "the criminal Ilum Claspskins of The Confederation of Roasting".
func (c *Context) identityDesc(id int) string {
	if id < 0 {
		return ""
	}
	ident, ok := c.Idx.Identity[id]
	if !ok || ident == nil {
		return fmt.Sprintf("identity #%d", id)
	}
	prof := ""
	if ident.Profession != "" {
		prof = "the " + ident.Profession + " "
	}
	name := ident.Name
	if ident.EntityId >= 0 {
		name += " of " + c.entity(ident.EntityId)
	}
	return prof + name
}

// hfList returns "a and b" or "a, b, and c" for a list of HF links.
func (c *Context) hfList(ids []int) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = c.hf(id)
	}
	return andList(parts)
}

func andList(parts []string) string {
	switch len(parts) {
	case 0:
		return ""
	case 1:
		return parts[0]
	case 2:
		return parts[0] + " and " + parts[1]
	default:
		return strings.Join(parts[:len(parts)-1], ", ") + ", and " + parts[len(parts)-1]
	}
}
