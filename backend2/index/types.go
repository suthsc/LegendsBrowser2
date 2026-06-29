package index

// Summary is a minimal in-memory record for one world object, used for list
// pages and link labels without seeking into the file.
type Summary struct {
	Id   int
	Name string
	Sub  string // race (HF), site type, entity type, etc.
}

// EventSummary captures just enough about an event to build routing maps
// (which HFs / sites / entities are involved) without keeping full event data.
type EventSummary struct {
	Id        int
	Year      int
	EventType string
	HfIds     []int
	SiteIds   []int
	EntityIds []int
	WcIds         []int
	ArtifactIds   []int
}

// WorldIndex holds byte offsets and tiny summaries for every object in the
// legends XML files. It is built once during the index phase and kept in memory.
type WorldIndex struct {
	File     string
	PlusFile string // empty when no legends_plus.xml found

	// Base-file byte offsets: id -> offset of the opening element tag.
	HfOffset       map[int]int64
	SiteOffset     map[int]int64
	EntityOffset   map[int]int64
	EventOffset    map[int]int64
	ArtifactOffset map[int]int64
	RegionOffset   map[int]int64

	// Plus-file byte offsets for merged types.
	HfPlusOffset       map[int]int64
	SitePlusOffset     map[int]int64
	EntityPlusOffset   map[int]int64
	ArtifactPlusOffset map[int]int64

	// Plus-only collection offsets.
	IdentityOffset     map[int]int64
	LandmassOffset     map[int]int64
	MountainPeakOffset map[int]int64

	// Tiny summaries for list pages and link labels.
	Hf       map[int]*Summary
	Site     map[int]*Summary
	Entity   map[int]*Summary
	Region   map[int]*Summary
	Artifact map[int]*Summary

	// Event routing: subject id -> sorted list of event ids.
	Events                map[int]*EventSummary
	EventsByHf            map[int][]int
	EventsBySite          map[int][]int
	EventsByEntity        map[int][]int
	EventsByWrittenContent map[int][]int
	EventsByArtifact       map[int][]int

	// KillsByHf: slayer HF id -> list of victim HF ids (from "hf died" events).
	KillsByHf map[int][]int

	// Plus-file event offsets: event id -> offset in legends_plus.xml.
	EventPlusOffset map[int]int64

	// WrittenContentOffset: written content id -> byte offset in base XML.
	WrittenContentOffset map[int]int64
	// WrittenContentName: written content id -> title string (from base XML).
	WrittenContentName map[int]string

	// Entity occasion and schedule lookup (from plus file).
	EntityOccasionName     map[int]map[int]string             // entity_id -> occasion_id -> name
	EntityScheduleType     map[int]map[int]map[int]string     // entity_id -> occasion_id -> schedule_id -> type
	EntityScheduleFeatures map[int]map[int]map[int][]ScheduleFeature // entity_id -> occasion_id -> schedule_id -> features

	// Art form names (from plus file).
	MusicalFormName map[int]string
	DanceFormName   map[int]string
	PoeticFormName  map[int]string

	// Site structure names: site_id -> local_id -> {Name, EntityId}.
	SiteStructure map[int]map[int]SiteStructSummary

	// Identity summaries: identity_id -> IdentitySummary.
	Identity map[int]*IdentitySummary
}

// IdentitySummary holds data about a false identity used in intrigue.
type IdentitySummary struct {
	Name       string
	Profession string
	EntityId   int
}

// SiteStructSummary holds the name and owning entity of a structure within a site.
type SiteStructSummary struct {
	Name     string
	EntityId int
}

// ScheduleFeature represents one feature element from an entity occasion schedule.
type ScheduleFeature struct {
	Type string // e.g. "storytelling", "dance_performance", "candles"
	Ref  int    // form id, hf id, or hist event id; -1 if unused
}

func NewWorldIndex(file string) *WorldIndex {
	return &WorldIndex{
		File:               file,
		HfOffset:           make(map[int]int64),
		SiteOffset:         make(map[int]int64),
		EntityOffset:       make(map[int]int64),
		EventOffset:        make(map[int]int64),
		ArtifactOffset:     make(map[int]int64),
		RegionOffset:       make(map[int]int64),
		HfPlusOffset:       make(map[int]int64),
		SitePlusOffset:     make(map[int]int64),
		EntityPlusOffset:   make(map[int]int64),
		ArtifactPlusOffset: make(map[int]int64),
		IdentityOffset:     make(map[int]int64),
		LandmassOffset:     make(map[int]int64),
		MountainPeakOffset: make(map[int]int64),
		Hf:                 make(map[int]*Summary),
		Site:               make(map[int]*Summary),
		Entity:             make(map[int]*Summary),
		Region:             make(map[int]*Summary),
		Artifact:           make(map[int]*Summary),
		Events:             make(map[int]*EventSummary),
		EventsByHf:         make(map[int][]int),
		EventsBySite:       make(map[int][]int),
		EventsByEntity:     make(map[int][]int),
		KillsByHf:              make(map[int][]int),
		EventsByWrittenContent: make(map[int][]int),
		EventsByArtifact:       make(map[int][]int),
		EventPlusOffset:    make(map[int]int64),
		WrittenContentOffset: make(map[int]int64),
		WrittenContentName: make(map[int]string),
		EntityOccasionName:     make(map[int]map[int]string),
		EntityScheduleType:     make(map[int]map[int]map[int]string),
		EntityScheduleFeatures: make(map[int]map[int]map[int][]ScheduleFeature),
		MusicalFormName:        make(map[int]string),
		DanceFormName:          make(map[int]string),
		PoeticFormName:         make(map[int]string),
		SiteStructure:          make(map[int]map[int]SiteStructSummary),
		Identity:               make(map[int]*IdentitySummary),
	}
}
