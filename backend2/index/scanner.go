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
var hfFields = map[string]bool{
	"hfid": true, "hfid2": true, "histfig": true,
	"hist_fig_id": true, "hist_figure_id": true, "new_histfig_id": true,
	// combat
	"slayer_hfid": true, "attacker_hfid": true, "defender_hfid": true,
	"attacker_general_hfid": true, "defender_general_hfid": true,
	"group_hfid": true, "group_1_hfid": true, "group_2_hfid": true,
	"woundee_hfid": true, "wounder_hfid": true,
	// identity / deception
	"trickster_hfid": true, "cover_hfid": true,
	"framer_hfid": true, "fooled_hfid": true, "plotter_hfid": true,
	"corruptor_hfid": true, "target_hfid": true,
	// positions / membership
	"appointer_hfid": true, "leader_hfid": true, "new_leader_hfid": true,
	"instigator_hfid": true, "pos_taker_hfid": true,
	// capture / abduction / enslavement
	"snatcher_hfid": true, "subduer_hfid": true, "seller_hfid": true,
	"enslaved_hfid": true, "freed_hfid": true, "freeing_hfid": true,
	"ransomed_hfid": true, "ransomer_hfid": true,
	// site / construction
	"builder_hfid": true, "site_hfid": true,
	// entity events
	"creator_hfid": true, "changer_hfid": true,
	// creature events
	"eater": true, "victim": true,
	// knowledge / arts
	"student_hfid": true, "teacher_hfid": true,
	"seeker_hfid": true, "speaker_hfid": true,
	// misc
	"winner_hfid": true, "gambler_hfid": true, "actor_hfid": true,
	"plotters_hfid": true, "saboteur_hfid": true,
	"convicted_hfid": true, "convicter_hfid": true,
	"corrupt_convicter_hfid": true, "implicated_hfid": true,
	// hf-hf link events (plus file uses <hf> and <hf_target>)
	"hf": true, "hf_target": true,
	// remove hf hf link (base file uses hfid_target); reputation events use hfid1
	"hfid_target": true, "hfid1": true,
	// trade events
	"trader_hfid": true,
}

// wcFields are XML element names that carry a written content ID in events.
var wcFields = map[string]bool{
	"wc_id": true,
}

// artifactFields are XML element names that carry an artifact ID in events.
var artifactFields = map[string]bool{
	"artifact_id": true,
}

// siteFields are XML element names that carry a site ID in events.
var siteFields = map[string]bool{
	"site_id": true, "site": true, "dest_site_id": true, "source_site_id": true,
	"new_site_id": true, "old_site_id": true, "moved_to_site_id": true,
}

// entityFields are XML element names that carry an entity/civ ID in events.
var entityFields = map[string]bool{
	"civ_id": true, "entity_id": true, "group_id": true,
	"attacker_civ_id": true, "defender_civ_id": true,
	"group_1_id": true, "group_2_id": true,
	"source_entity_id": true, "target_entity_id": true, "dest_entity_id": true,
	// site ownership
	"site_civ_id": true, "resident_civ_id": true,
	// alliance / intrigue
	"initiating_enid": true, "joining_enid": true,
	"contactor_enid": true, "contacted_enid": true,
	"persecutor_enid": true, "target_enid": true,
	"convicter_enid": true, "corrupt_convicter_enid": true,
	"corruptor_enid": true,
	// trade / mercs
	"attacker_merc_enid": true, "defender_merc_enid": true,
	"payer_entity_id": true,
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
			if err := scanSitesWithStructures(d, idx); err != nil {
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
				name := nodes["name"]
				if name == "" {
					name = nodes["item.name_string"]
				}
				idx.Artifact[id] = &Summary{Id: id, Name: name}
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
					if val == "" {
						continue
					}
					v, err := strconv.Atoi(val)
					if err != nil || v < 0 {
						// skip non-numeric values and DF's -1 "not set" sentinel
						continue
					}
					if hfFields[name] {
						es.HfIds = appendUniq(es.HfIds, v)
					} else if siteFields[name] {
						es.SiteIds = appendUniq(es.SiteIds, v)
					} else if entityFields[name] {
						es.EntityIds = appendUniq(es.EntityIds, v)
					} else if wcFields[name] {
						es.WcIds = appendUniq(es.WcIds, v)
					} else if artifactFields[name] {
						es.ArtifactIds = appendUniq(es.ArtifactIds, v)
					}
				}

				// Derive kills: when an HF dies at another's hand, credit the slayer.
				if nodes["type"] == "hf died" {
					victim := parseInt(nodes["hfid"])
					slayer := parseInt(nodes["slayer_hfid"])
					if slayer >= 0 && victim >= 0 {
						idx.KillsByHf[slayer] = appendUniq(idx.KillsByHf[slayer], victim)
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
				for _, wcid := range es.WcIds {
					idx.EventsByWrittenContent[wcid] = append(idx.EventsByWrittenContent[wcid], id)
				}
				for _, aid := range es.ArtifactIds {
					idx.EventsByArtifact[aid] = append(idx.EventsByArtifact[aid], id)
				}
			}); err != nil {
				return err
			}
		case "written_contents":
			if err := scanCollection(d, "written_content", func(offset int64, nodes map[string]string) {
				id := parseInt(nodes["id"])
				idx.WrittenContentOffset[id] = offset
				if title := nodes["title"]; title != "" {
					idx.WrittenContentName[id] = title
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
		case "artifacts":
			if err := scanCollection(d, "artifact", func(offset int64, nodes map[string]string) {
				id := parseInt(nodes["id"])
				idx.ArtifactPlusOffset[id] = offset
			}); err != nil {
				return err
			}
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
			if err := scanEntitiesPlus(d, idx); err != nil {
				return err
			}
		case "identities":
			if err := scanCollection(d, "identity", func(offset int64, nodes map[string]string) {
				id := parseInt(nodes["id"])
				idx.IdentityOffset[id] = offset
				if id >= 0 && nodes["name"] != "" {
					idx.Identity[id] = &IdentitySummary{
						Name:       nodes["name"],
						Profession: nodes["profession"],
						EntityId:   parseInt(nodes["entity_id"]),
					}
				}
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
		case "musical_forms":
			if err := scanCollection(d, "musical_form", func(_ int64, nodes map[string]string) {
				idx.MusicalFormName[parseInt(nodes["id"])] = nodes["name"]
			}); err != nil {
				return err
			}
		case "dance_forms":
			if err := scanCollection(d, "dance_form", func(_ int64, nodes map[string]string) {
				idx.DanceFormName[parseInt(nodes["id"])] = nodes["name"]
			}); err != nil {
				return err
			}
		case "poetic_forms":
			if err := scanCollection(d, "poetic_form", func(_ int64, nodes map[string]string) {
				idx.PoeticFormName[parseInt(nodes["id"])] = nodes["name"]
			}); err != nil {
				return err
			}
		case "historical_events":
			if err := scanCollection(d, "historical_event", func(offset int64, nodes map[string]string) {
				id := parseInt(nodes["id"])
				idx.EventPlusOffset[id] = offset
				// Plus file uses different field names for routing (histfig, site, entity
				// vs hfid/hist_figure_id, site_id, entity_id in base). Add any routing
				// entries the base scan missed — appendUniq prevents duplicates.
				for _, hfKey := range []string{"histfig", "hf", "hf_target", "hfid1", "hfid2"} {
					if v, ok := nodes[hfKey]; ok {
						if hfid, err := strconv.Atoi(v); err == nil && hfid >= 0 {
							idx.EventsByHf[hfid] = appendUniq(idx.EventsByHf[hfid], id)
						}
					}
				}
				if v, ok := nodes["site"]; ok {
					if siteid, err := strconv.Atoi(v); err == nil && siteid >= 0 {
						idx.EventsBySite[siteid] = appendUniq(idx.EventsBySite[siteid], id)
					}
				}
				if v, ok := nodes["entity"]; ok {
					if entityid, err := strconv.Atoi(v); err == nil && entityid >= 0 {
						idx.EventsByEntity[entityid] = appendUniq(idx.EventsByEntity[entityid], id)
					}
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

// scanSitesWithStructures scans the <sites> collection, recording site offsets
// and summaries, and also indexing structure names into idx.SiteStructure.
// Called with the decoder positioned just after the opening <sites> tag (depth=0).
func scanSitesWithStructures(d *xml.Decoder, idx *WorldIndex) error {
	// depth counts open elements below <sites>:
	//   0 = inside <sites>
	//   1 = inside <site>      (direct child of <sites>)
	//   2 = inside <name> etc  (direct children of <site>)
	//   3 = inside <structure> (inside <structures>)
	//   4 = inside <local_id>  (children of <structure>)
	depth := 0
	siteId := -1
	siteOffset := int64(0)
	siteName := ""
	siteType := ""
	var curElem string

	structLocalId := -1
	structName := ""
	structEntityId := -1

	for {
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
			depth++
			curElem = t.Name.Local
			switch depth {
			case 1: // <site>
				siteOffset = offset
				siteId = -1
				siteName = ""
				siteType = ""
			case 3: // <structure> (inside <structures>)
				if t.Name.Local == "structure" {
					structLocalId = -1
					structName = ""
					structEntityId = -1
				}
			}

		case xml.CharData:
			text := strings.TrimSpace(string(t))
			if text == "" {
				break
			}
			switch depth {
			case 2: // direct child of <site>
				switch curElem {
				case "id":
					siteId = parseInt(text)
				case "name":
					siteName = text
				case "type":
					siteType = text
				}
			case 4: // child of <structure>
				switch curElem {
				case "local_id":
					structLocalId = parseInt(text)
				case "name":
					structName = text
				case "entity_id":
					structEntityId = parseInt(text)
				}
			}

		case xml.EndElement:
			switch depth {
			case 1: // </site>
				if siteId >= 0 {
					idx.SiteOffset[siteId] = siteOffset
					idx.Site[siteId] = &Summary{Id: siteId, Name: siteName, Sub: siteType}
				}
			case 3: // </structure>
				if t.Name.Local == "structure" && siteId >= 0 && structLocalId >= 0 && structName != "" {
					if _, ok := idx.SiteStructure[siteId]; !ok {
						idx.SiteStructure[siteId] = make(map[int]SiteStructSummary)
					}
					idx.SiteStructure[siteId][structLocalId] = SiteStructSummary{
						Name:     structName,
						EntityId: structEntityId,
					}
				}
			}
			depth--
			curElem = ""
			if depth < 0 {
				return nil
			}
		}
	}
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
// flat map and consumes up through the closing end element. Depth-2 elements
// are stored by their own name; depth-3 elements are stored as "parent.child".
func decodeNodes(d *xml.Decoder) (map[string]string, error) {
	nodes := make(map[string]string)
	depth := 1
	var parent, current string
	for {
		tok, err := d.Token()
		if err != nil {
			return nodes, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			if depth == 2 {
				parent = t.Name.Local
			}
			current = t.Name.Local
		case xml.CharData:
			text := strings.TrimSpace(string(t))
			if text == "" {
				continue
			}
			if depth == 2 && current != "" {
				nodes[current] = text
			} else if depth == 3 && parent != "" && current != "" {
				nodes[parent+"."+current] = text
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

// scanEntitiesPlus scans the <entities> collection from the plus file, recording
// EntityPlusOffset and extracting occasion/schedule data into the index.
func scanEntitiesPlus(d *xml.Decoder, idx *WorldIndex) error {
	depth := 0
	entityId := -1
	occasionId := -1
	scheduleId := -1
	var curFeatureType string
	curFeatureRef := -1
	var path []string // element name stack below <entity>

	for {
		tok, err := d.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			path = append(path, t.Name.Local)
			// Reset current feature state when entering a new <feature> element.
			if len(path) == 4 && t.Name.Local == "feature" {
				curFeatureType = ""
				curFeatureRef = -1
			}
		case xml.CharData:
			text := strings.TrimSpace(string(t))
			if text == "" || len(path) == 0 {
				break
			}
			elem := path[len(path)-1]
			switch len(path) {
			case 2: // direct child of <entity>
				if elem == "id" {
					entityId = parseInt(text)
					// Record plus offset — we use the position just before this element.
					// The precise offset doesn't matter for our usage; use a sentinel.
					idx.EntityPlusOffset[entityId] = 0
				}
			case 3: // child of <occasion>
				if path[len(path)-2] == "occasion" {
					switch elem {
					case "id":
						occasionId = parseInt(text)
					case "name":
						if entityId >= 0 && occasionId >= 0 {
							if idx.EntityOccasionName[entityId] == nil {
								idx.EntityOccasionName[entityId] = make(map[int]string)
							}
							idx.EntityOccasionName[entityId][occasionId] = text
						}
					}
				}
			case 4: // child of <schedule>
				if path[len(path)-2] == "schedule" {
					switch elem {
					case "id":
						scheduleId = parseInt(text)
					case "type":
						if entityId >= 0 && occasionId >= 0 && scheduleId >= 0 {
							if idx.EntityScheduleType[entityId] == nil {
								idx.EntityScheduleType[entityId] = make(map[int]map[int]string)
							}
							if idx.EntityScheduleType[entityId][occasionId] == nil {
								idx.EntityScheduleType[entityId][occasionId] = make(map[int]string)
							}
							idx.EntityScheduleType[entityId][occasionId][scheduleId] = text
						}
					}
				}
			case 5: // child of <feature> (inside <schedule>)
				if path[len(path)-2] == "feature" {
					switch elem {
					case "type":
						curFeatureType = text
					case "reference":
						curFeatureRef = parseInt(text)
					}
				}
			}
		case xml.EndElement:
			// Save completed feature when leaving </feature>.
			if len(path) == 4 && path[len(path)-1] == "feature" &&
				curFeatureType != "" && entityId >= 0 && occasionId >= 0 && scheduleId >= 0 {
				if idx.EntityScheduleFeatures[entityId] == nil {
					idx.EntityScheduleFeatures[entityId] = make(map[int]map[int][]ScheduleFeature)
				}
				if idx.EntityScheduleFeatures[entityId][occasionId] == nil {
					idx.EntityScheduleFeatures[entityId][occasionId] = make(map[int][]ScheduleFeature)
				}
				idx.EntityScheduleFeatures[entityId][occasionId][scheduleId] = append(
					idx.EntityScheduleFeatures[entityId][occasionId][scheduleId],
					ScheduleFeature{Type: curFeatureType, Ref: curFeatureRef},
				)
			}
			if len(path) > 0 {
				path = path[:len(path)-1]
			}
			depth--
			if depth < 0 {
				// left <entities>
				return nil
			}
			if depth == 0 {
				// left an <entity>; reset per-entity state
				entityId = -1
				occasionId = -1
				scheduleId = -1
			}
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
