package index

import (
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/robertjanetzko/LegendsBrowser2/backend2/xmlutil"
)

// hfFields are XML element names that carry a historical figure ID in events.
// This is a best-effort union across all event types.
var hfFields = map[string]bool{
	"hfid": true, "hfid2": true, "histfig": true, "hist_fig_id": true,
	"slayer_hfid": true, "target_hfid": true, "attacker_hfid": true,
	"defender_hfid": true, "group_hfid": true, "woundee_hfid": true,
	"wounder_hfid": true, "trickster_hfid": true, "cover_hfid": true,
	"plotters_hfid": true, "subduer_hfid": true, "changer_hfid": true,
	"hist_figure_id": true, "new_histfig_id": true,
}

// siteFields are XML element names that carry a site ID in events.
var siteFields = map[string]bool{
	"site_id": true, "site": true, "dest_site_id": true, "source_site_id": true,
	"new_site_id": true, "old_site_id": true,
}

// entityFields are XML element names that carry an entity/civ ID in events.
var entityFields = map[string]bool{
	"civ_id": true, "entity_id": true, "group_id": true,
	"attacker_civ_id": true, "defender_civ_id": true,
	"group_1_id": true, "group_2_id": true,
	"source_entity_id": true, "target_entity_id": true,
}

// ScanBase scans the base legends.xml file, building offset maps and summaries.
func ScanBase(idx *WorldIndex, progress func(int64)) error {
	f, err := os.Open(idx.File)
	if err != nil {
		return err
	}
	defer f.Close()

	pr := &progressReader{r: f, cb: progress}
	d := xmlutil.NewDecoder(pr)

	// Navigate into <df_world>
	if err := seekToElement(d, "df_world"); err != nil {
		return err
	}

	// Process each top-level collection inside <df_world>
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}

		switch se.Name.Local {
		case "historical_figures":
			if err := scanCollection(d, "historical_figure", func(offset int64, nodes map[string]string) {
				id := parseInt(nodes["id"])
				idx.HfOffset[id] = offset
				idx.Hf[id] = &Summary{Id: id, Name: nodes["name"], Sub: nodes["race"]}
			}); err != nil {
				return err
			}
		case "sites":
			if err := scanCollection(d, "site", func(offset int64, nodes map[string]string) {
				id := parseInt(nodes["id"])
				idx.SiteOffset[id] = offset
				idx.Site[id] = &Summary{Id: id, Name: nodes["name"], Sub: nodes["type"]}
			}); err != nil {
				return err
			}
		case "entities":
			if err := scanCollection(d, "entity", func(offset int64, nodes map[string]string) {
				id := parseInt(nodes["id"])
				idx.EntityOffset[id] = offset
				idx.Entity[id] = &Summary{Id: id, Name: nodes["name"], Sub: nodes["type"]}
			}); err != nil {
				return err
			}
		case "regions":
			if err := scanCollection(d, "region", func(offset int64, nodes map[string]string) {
				id := parseInt(nodes["id"])
				idx.RegionOffset[id] = offset
				idx.Region[id] = &Summary{Id: id, Name: nodes["name"], Sub: nodes["type"]}
			}); err != nil {
				return err
			}
		case "artifacts":
			if err := scanCollection(d, "artifact", func(offset int64, nodes map[string]string) {
				id := parseInt(nodes["id"])
				idx.ArtifactOffset[id] = offset
			}); err != nil {
				return err
			}
		case "historical_events":
			if err := scanCollection(d, "historical_event", func(offset int64, nodes map[string]string) {
				id := parseInt(nodes["id"])
				idx.EventOffset[id] = offset

				es := &EventSummary{
					Id:        id,
					Year:      parseInt(nodes["year"]),
					EventType: nodes["type"],
				}

				for name, val := range nodes {
					v := parseInt(val)
					if v <= 0 {
						continue
					}
					if hfFields[name] {
						es.HfIds = appendUniq(es.HfIds, v)
					} else if siteFields[name] {
						es.SiteIds = appendUniq(es.SiteIds, v)
					} else if entityFields[name] {
						es.EntityIds = appendUniq(es.EntityIds, v)
					}
				}

				idx.Events[id] = es
				for _, hfid := range es.HfIds {
					idx.EventsByHf[hfid] = append(idx.EventsByHf[hfid], id)
				}
				for _, sid := range es.SiteIds {
					idx.EventsBySite[sid] = append(idx.EventsBySite[sid], id)
				}
				for _, eid := range es.EntityIds {
					idx.EventsByEntity[eid] = append(idx.EventsByEntity[eid], id)
				}
			}); err != nil {
				return err
			}
		default:
			if err := d.Skip(); err != nil && err != io.EOF {
				return err
			}
		}
	}
	return nil
}

// ScanPlus scans the legends_plus.xml file for plus-file offsets.
func ScanPlus(idx *WorldIndex, progress func(int64)) error {
	if idx.PlusFile == "" {
		return nil
	}
	f, err := os.Open(idx.PlusFile)
	if err != nil {
		return err
	}
	defer f.Close()

	pr := &progressReader{r: f, cb: progress}
	d := xmlutil.NewDecoder(pr)

	if err := seekToElement(d, "df_world"); err != nil {
		return err
	}

	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		se, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}

		switch se.Name.Local {
		case "historical_figures":
			if err := scanCollection(d, "historical_figure", func(offset int64, nodes map[string]string) {
				id := parseInt(nodes["id"])
				idx.HfPlusOffset[id] = offset
			}); err != nil {
				return err
			}
		case "sites":
			if err := scanCollection(d, "site", func(offset int64, nodes map[string]string) {
				id := parseInt(nodes["id"])
				idx.SitePlusOffset[id] = offset
			}); err != nil {
				return err
			}
		case "entities":
			if err := scanCollection(d, "entity", func(offset int64, nodes map[string]string) {
				id := parseInt(nodes["id"])
				idx.EntityPlusOffset[id] = offset
			}); err != nil {
				return err
			}
		case "identities":
			if err := scanCollection(d, "identity", func(offset int64, nodes map[string]string) {
				id := parseInt(nodes["id"])
				idx.IdentityOffset[id] = offset
			}); err != nil {
				return err
			}
		case "landmasses":
			if err := scanCollection(d, "landmass", func(offset int64, nodes map[string]string) {
				id := parseInt(nodes["id"])
				idx.LandmassOffset[id] = offset
			}); err != nil {
				return err
			}
		case "mountain_peaks":
			if err := scanCollection(d, "mountain_peak", func(offset int64, nodes map[string]string) {
				id := parseInt(nodes["id"])
				idx.MountainPeakOffset[id] = offset
			}); err != nil {
				return err
			}
		default:
			if err := d.Skip(); err != nil && err != io.EOF {
				return err
			}
		}
	}
	return nil
}

// BuildIndex runs ScanBase (and ScanPlus if the plus file exists) and returns
// a fully populated WorldIndex.
func BuildIndex(file string, progress func(int64)) (*WorldIndex, error) {
	idx := NewWorldIndex(file)

	fmt.Println("Indexing:", file)
	if err := ScanBase(idx, progress); err != nil {
		return nil, err
	}

	// Check for companion plus file.
	plusFile := strings.Replace(file, "-legends.xml", "-legends_plus.xml", 1)
	if _, err := os.Stat(plusFile); err == nil {
		idx.PlusFile = plusFile
		fmt.Println("Indexing plus:", plusFile)
		if err := ScanPlus(idx, progress); err != nil {
			return nil, err
		}
	}

	return idx, nil
}

// scanCollection reads child elements of the current collection element,
// calling fn for each with the element's byte offset and a flat map of its
// direct child text nodes.
func scanCollection(d *xml.Decoder, childName string, fn func(int64, map[string]string)) error {
	depth := 1
	for {
		// Capture offset just before reading the next token.
		offset := d.InputOffset()
		tok, err := d.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}

		switch t := tok.(type) {
		case xml.StartElement:
			if depth == 1 && t.Name.Local == childName {
				nodes, err := decodeNodes(d)
				if err != nil {
					return err
				}
				fn(offset, nodes)
				// decodeNodes consumed up to and including the end element.
			} else {
				depth++
			}
		case xml.EndElement:
			depth--
			if depth == 0 {
				return nil
			}
		}
	}
}

// decodeNodes reads child text-content elements of the current element into a
// flat map and consumes up through the closing end element.
func decodeNodes(d *xml.Decoder) (map[string]string, error) {
	nodes := make(map[string]string)
	depth := 1
	var current string
	for {
		tok, err := d.Token()
		if err != nil {
			return nodes, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			current = t.Name.Local
		case xml.CharData:
			if depth == 2 && current != "" {
				nodes[current] = strings.TrimSpace(string(t))
			}
		case xml.EndElement:
			depth--
			if depth == 0 {
				return nodes, nil
			}
			current = ""
		}
	}
}

// seekToElement advances the decoder until it finds the named start element.
func seekToElement(d *xml.Decoder, name string) error {
	for {
		tok, err := d.Token()
		if err != nil {
			return err
		}
		if se, ok := tok.(xml.StartElement); ok && se.Name.Local == name {
			return nil
		}
	}
}

func parseInt(s string) int {
	v, _ := strconv.Atoi(s)
	return v
}

func appendUniq(s []int, v int) []int {
	for _, x := range s {
		if x == v {
			return s
		}
	}
	return append(s, v)
}

// progressReader wraps an io.Reader and calls cb with the current byte position
// after each read, allowing progress tracking during the scan.
type progressReader struct {
	r   io.Reader
	pos int64
	cb  func(int64)
}

func (p *progressReader) Read(b []byte) (int, error) {
	n, err := p.r.Read(b)
	p.pos += int64(n)
	if p.cb != nil {
		p.cb(p.pos)
	}
	return n, err
}
