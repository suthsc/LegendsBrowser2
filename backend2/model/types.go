package model

// HistoricalFigure holds the narrative-relevant fields for a legend person/creature.
// xml tags match the element names produced by Dwarf Fortress legends XML export.
type HistoricalFigure struct {
	Id          int    `xml:"id"`
	Name        string `xml:"name"`
	Race        string `xml:"race"`
	Caste       string `xml:"caste"`
	Sex         int    `xml:"sex"`
	BirthYear   int    `xml:"birth_year"`
	DeathYear   int    `xml:"death_year"`
	AssocType   string `xml:"associated_type"`
	Deity       bool   `xml:"deity"`
	Force       bool   `xml:"force"`
	Ghost       bool   `xml:"ghost"`
	Animated    bool   `xml:"animated"`
	Adventurer  bool   `xml:"adventurer"`
	Sphere      []string            `xml:"sphere"`
	Goal        []string            `xml:"goal"`
	EntityLink  []HfEntityLink      `xml:"entity_link"`
	SiteLink    []HfSiteLink        `xml:"site_link"`
	HfLink      []HfHfLink          `xml:"hf_link"`
	HoldsArtifact []int             `xml:"holds_artifact"`
	ActiveInteraction []string      `xml:"active_interaction"`
}

type HfEntityLink struct {
	EntityId     int    `xml:"entity_id"`
	LinkType     string `xml:"link_type"`
	LinkStrength int    `xml:"link_strength"`
}

type HfSiteLink struct {
	OccupationId int    `xml:"occupation_id"`
	SiteId       int    `xml:"site_id"`
	SubId        int    `xml:"sub_id"`
	LinkType     string `xml:"link_type"`
}

type HfHfLink struct {
	Hfid         int    `xml:"hfid"`
	LinkType     string `xml:"link_type"`
	LinkStrength int    `xml:"link_strength"`
}

// Site holds location data.
type Site struct {
	Id         int    `xml:"id"`
	Name       string `xml:"name"`
	Type       string `xml:"type"`
	Coords     string `xml:"coords"`
	Rectangle  string `xml:"rectangle"`
	CivId      int    `xml:"civ_id"`
	CurOwnerId int    `xml:"cur_owner_id"`
}

// Entity holds civilization/group data.
type Entity struct {
	Id   int    `xml:"id"`
	Name string `xml:"name"`
	Type string `xml:"type"`
	Race string `xml:"race"`
}

// Region holds geographical region data.
type Region struct {
	Id   int    `xml:"id"`
	Name string `xml:"name"`
	Type string `xml:"type"`
}

// ArtifactItem holds the nested <item> element inside an artifact.
type ArtifactItem struct {
	NameString           string `xml:"name_string"`
	PageWrittenContentId int    `xml:"page_written_content_id"`
}

// Artifact holds item data.
type Artifact struct {
	Id          int          `xml:"id"`
	Name        string       `xml:"name"`
	SiteId      int          `xml:"site_id"`
	HolderHfid  int          `xml:"holder_hfid"`
	Item        ArtifactItem `xml:"item"`
	ItemType    string       `xml:"item_type"`
	ItemSubtype string       `xml:"item_subtype"`
	Mat         string       `xml:"mat"`
}

// DisplayName returns the artifact's name, falling back to the nested item name_string.
func (a *Artifact) DisplayName() string {
	if a.Name != "" {
		return a.Name
	}
	return a.Item.NameString
}

// WrittenContent holds a written work entry.
type WrittenContent struct {
	Id       int      `xml:"id"`
	Title    string   `xml:"title"`
	Form     string   `xml:"form"`
	FormId   int      `xml:"form_id"`
	AuthorHfid int    `xml:"author_hfid"`
	Style    []string `xml:"style"`
}

// HistoricalEvent is a flat catch-all for the common fields present in any
// event, plus the type-specific child elements decoded into a raw node map via
// RawNodes. Callers use RawNodes for type-specific rendering.
type HistoricalEvent struct {
	Id         int    `xml:"id"`
	Year       int    `xml:"year"`
	Seconds72  int    `xml:"seconds72"`
	EventType  string `xml:"type"`
}
