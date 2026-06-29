package server

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/robertjanetzko/LegendsBrowser2/backend2/index"
	"github.com/robertjanetzko/LegendsBrowser2/backend2/model"
)

type serverContext struct {
	idx       *index.WorldIndex
	isLoading bool
	progress  loadProgress
}

type DfServer struct {
	router    *mux.Router
	ctx       *serverContext
	templates *template.Template
}

type loadProgress struct {
	Message string
	Pos     int64
	Total   int64
}

func StartServer(file string, port int) error {
	srv := &DfServer{
		router: mux.NewRouter().StrictSlash(true),
		ctx:    &serverContext{},
	}

	if err := srv.loadTemplates(); err != nil {
		return err
	}

	// Start index build in background if file specified.
	if file != "" {
		srv.ctx.isLoading = true
		go srv.buildIndex(file)
	}

	srv.registerRoutes()

	OpenBrowser(fmt.Sprintf("http://localhost:%d", port))
	return http.ListenAndServe(fmt.Sprintf(":%d", port), srv.router)
}

func (srv *DfServer) registerRoutes() {
	r := srv.router

	r.HandleFunc("/load/progress", srv.handleProgress)
	r.HandleFunc("/load", srv.handleLoad)

	r.HandleFunc("/hfs", srv.requireIndex(srv.handleHfList))
	r.HandleFunc("/hf/{id}", srv.requireIndex(srv.handleHf))

	r.HandleFunc("/sites", srv.requireIndex(srv.handleSiteList))
	r.HandleFunc("/site/{id}", srv.requireIndex(srv.handleSite))

	r.HandleFunc("/entities", srv.requireIndex(srv.handleEntityList))
	r.HandleFunc("/entity/{id}", srv.requireIndex(srv.handleEntity))

	r.HandleFunc("/event/{id}", srv.requireIndex(srv.handleEvent))

	r.HandleFunc("/artifact/{id}", srv.requireIndex(srv.handleArtifact))
	r.HandleFunc("/writtencontent/{id}", srv.requireIndex(srv.handleWrittenContent))

	r.HandleFunc("/", srv.requireIndex(srv.handleIndex))
}

// requireIndex is middleware that redirects to /load if no index is ready.
func (srv *DfServer) requireIndex(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if srv.ctx.isLoading {
			http.Redirect(w, r, "/load", http.StatusSeeOther)
			return
		}
		if srv.ctx.idx == nil {
			http.Redirect(w, r, "/load", http.StatusSeeOther)
			return
		}
		next(w, r)
	}
}

func (srv *DfServer) handleProgress(w http.ResponseWriter, r *http.Request) {
	p := srv.ctx.progress
	pct := 0.0
	if p.Total > 0 {
		pct = float64(p.Pos*100) / float64(p.Total)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"msg":      p.Message,
		"progress": pct,
		"done":     !srv.ctx.isLoading && srv.ctx.idx != nil,
	})
}

func (srv *DfServer) handleLoad(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		file := r.FormValue("file")
		if file != "" {
			srv.ctx.isLoading = true
			srv.ctx.idx = nil
			go srv.buildIndex(file)
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
	}

	path := r.URL.Query().Get("p")
	if path == "" {
		var err error
		path, err = os.UserHomeDir()
		if err != nil {
			path = "/"
		}
	}

	entries, _ := os.ReadDir(path)
	// Filter to relevant files and directories.
	var dirs []string
	var files []string
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		} else if strings.HasSuffix(e.Name(), "-legends.xml") {
			files = append(files, e.Name())
		}
	}

	srv.render(w, "load.html", map[string]any{
		"Title": "Load File — Legends Browser 2",
		"Path":  path,
		"Dirs":  dirs,
		"Files": files,
	})
}

func (srv *DfServer) handleIndex(w http.ResponseWriter, r *http.Request) {
	idx := srv.ctx.idx
	srv.render(w, "index.html", map[string]any{
		"Title":       "Legends Browser 2",
		"HfCount":     len(idx.Hf),
		"SiteCount":   len(idx.Site),
		"EntityCount": len(idx.Entity),
		"EventCount":  len(idx.Events),
	})
}

func (srv *DfServer) handleHfList(w http.ResponseWriter, r *http.Request) {
	idx := srv.ctx.idx
	summaries := make([]*index.Summary, 0, len(idx.Hf))
	for _, s := range idx.Hf {
		summaries = append(summaries, s)
	}
	sort.Slice(summaries, func(i, j int) bool { return summaries[i].Name < summaries[j].Name })
	srv.render(w, "hflist.html", map[string]any{"Title": "Historical Figures", "Hfs": summaries})
}

// FamilyMember represents one relative in the family tree, plus their own
// immediate relatives one level further out (grandparents or grandchildren).
type FamilyMember struct {
	Id       int
	LinkType string
	Relatives []FamilyMember
}

// FamilyTree holds the pre-built family tree data for one focal HF.
type FamilyTree struct {
	Parents  []FamilyMember
	Spouses  []FamilyMember
	Children []FamilyMember
}

func (srv *DfServer) buildFamilyTree(hf *model.HistoricalFigure) *FamilyTree {
	ft := &FamilyTree{}
	idx := srv.ctx.idx

	familyTypes := map[string]bool{
		"father": true, "mother": true, "child": true,
		"spouse": true, "deceased spouse": true, "former spouse": true,
	}

	for _, link := range hf.HfLink {
		if !familyTypes[link.LinkType] {
			continue
		}
		m := FamilyMember{Id: link.Hfid, LinkType: link.LinkType}

		// Decode one more generation to populate grandparents / grandchildren.
		if offset, ok := idx.HfOffset[link.Hfid]; ok {
			if rel, err := model.DecodeHf(idx.File, offset); err == nil {
				for _, rlink := range rel.HfLink {
					if rlink.LinkType == "father" || rlink.LinkType == "mother" || rlink.LinkType == "child" {
						m.Relatives = append(m.Relatives, FamilyMember{Id: rlink.Hfid, LinkType: rlink.LinkType})
					}
				}
			}
		}

		switch link.LinkType {
		case "father", "mother":
			ft.Parents = append(ft.Parents, m)
		case "child":
			ft.Children = append(ft.Children, m)
		default:
			ft.Spouses = append(ft.Spouses, m)
		}
	}
	return ft
}

func (srv *DfServer) handleHf(w http.ResponseWriter, r *http.Request) {
	id := pathInt(r, "id")
	idx := srv.ctx.idx
	offset, ok := idx.HfOffset[id]
	if !ok {
		http.NotFound(w, r)
		return
	}
	hf, err := model.DecodeHf(idx.File, offset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Merge plus data if available.
	if idx.PlusFile != "" {
		if pOffset, ok := idx.HfPlusOffset[id]; ok {
			if hfPlus, err := model.DecodeHf(idx.PlusFile, pOffset); err == nil {
				mergeHf(hf, hfPlus)
			}
		}
	}

	// Collect events for this HF.
	events := srv.resolveRenderedEvents(idx.EventsByHf[id])

	title := hf.Name
	if title == "" {
		title = fmt.Sprintf("HF #%d", id)
	}
	srv.render(w, "hf.html", map[string]any{
		"Title":      title + " — Legends Browser 2",
		"Hf":         hf,
		"Events":     events,
		"Kills":      idx.KillsByHf[id],
		"Idx":        idx,
		"FamilyTree": srv.buildFamilyTree(hf),
	})
}

func (srv *DfServer) handleSiteList(w http.ResponseWriter, r *http.Request) {
	idx := srv.ctx.idx
	summaries := make([]*index.Summary, 0, len(idx.Site))
	for _, s := range idx.Site {
		summaries = append(summaries, s)
	}
	sort.Slice(summaries, func(i, j int) bool { return summaries[i].Name < summaries[j].Name })
	srv.render(w, "sitelist.html", map[string]any{"Title": "Sites", "Sites": summaries})
}

func (srv *DfServer) handleSite(w http.ResponseWriter, r *http.Request) {
	id := pathInt(r, "id")
	idx := srv.ctx.idx
	offset, ok := idx.SiteOffset[id]
	if !ok {
		http.NotFound(w, r)
		return
	}
	site, err := model.DecodeSite(idx.File, offset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	events := srv.resolveRenderedEvents(idx.EventsBySite[id])
	srv.render(w, "site.html", map[string]any{
		"Title":  site.Name + " — Legends Browser 2",
		"Site":   site,
		"Events": events,
		"Idx":    idx,
	})
}

func (srv *DfServer) handleEntityList(w http.ResponseWriter, r *http.Request) {
	idx := srv.ctx.idx
	summaries := make([]*index.Summary, 0, len(idx.Entity))
	for _, s := range idx.Entity {
		summaries = append(summaries, s)
	}
	sort.Slice(summaries, func(i, j int) bool { return summaries[i].Name < summaries[j].Name })
	srv.render(w, "entitylist.html", map[string]any{"Title": "Entities", "Entities": summaries})
}

func (srv *DfServer) handleEntity(w http.ResponseWriter, r *http.Request) {
	id := pathInt(r, "id")
	idx := srv.ctx.idx
	offset, ok := idx.EntityOffset[id]
	if !ok {
		http.NotFound(w, r)
		return
	}
	entity, err := model.DecodeEntity(idx.File, offset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	events := srv.resolveRenderedEvents(idx.EventsByEntity[id])
	srv.render(w, "entity.html", map[string]any{
		"Title":  entity.Name + " — Legends Browser 2",
		"Entity": entity,
		"Events": events,
		"Idx":    idx,
	})
}

func (srv *DfServer) handleEvent(w http.ResponseWriter, r *http.Request) {
	id := pathInt(r, "id")
	idx := srv.ctx.idx
	offset, ok := idx.EventOffset[id]
	if !ok {
		http.NotFound(w, r)
		return
	}
	nodes, err := model.DecodeEventNodes(idx.File, offset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	srv.render(w, "event.html", map[string]any{
		"Title": fmt.Sprintf("Event #%d — Legends Browser 2", id),
		"Nodes": nodes,
		"Idx":   idx,
	})
}

func (srv *DfServer) handleArtifact(w http.ResponseWriter, r *http.Request) {
	id := pathInt(r, "id")
	idx := srv.ctx.idx
	offset, ok := idx.ArtifactOffset[id]
	if !ok {
		http.NotFound(w, r)
		return
	}
	artifact, err := model.DecodeArtifact(idx.File, offset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if idx.PlusFile != "" {
		if pOffset, ok := idx.ArtifactPlusOffset[id]; ok {
			if plus, err := model.DecodeArtifact(idx.PlusFile, pOffset); err == nil {
				if plus.ItemType != "" {
					artifact.ItemType = plus.ItemType
				}
				if plus.ItemSubtype != "" {
					artifact.ItemSubtype = plus.ItemSubtype
				}
				if plus.Mat != "" {
					artifact.Mat = plus.Mat
				}
			}
		}
	}
	events := srv.resolveRenderedEvents(idx.EventsByArtifact[id])
	title := artifact.Name
	if title == "" {
		title = fmt.Sprintf("Artifact #%d", id)
	}
	srv.render(w, "artifact.html", map[string]any{
		"Title":    title + " — Legends Browser 2",
		"Artifact": artifact,
		"Events":   events,
		"Idx":      idx,
	})
}

func (srv *DfServer) handleWrittenContent(w http.ResponseWriter, r *http.Request) {
	id := pathInt(r, "id")
	idx := srv.ctx.idx
	offset, ok := idx.WrittenContentOffset[id]
	if !ok {
		http.NotFound(w, r)
		return
	}
	wc, err := model.DecodeWrittenContent(idx.File, offset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	events := srv.resolveRenderedEvents(idx.EventsByWrittenContent[id])
	title := wc.Title
	if title == "" {
		title = fmt.Sprintf("Written Content #%d", id)
	}
	srv.render(w, "writtencontent.html", map[string]any{
		"Title":          title + " — Legends Browser 2",
		"WrittenContent": wc,
		"Events":         events,
		"Idx":            idx,
	})
}

type renderedEvent struct {
	Summary *index.EventSummary
	Nodes   map[string]string
}

// resolveRenderedEvents decodes full event node maps for a list of event IDs,
// sorted by year.
func (srv *DfServer) resolveRenderedEvents(ids []int) []*renderedEvent {
	idx := srv.ctx.idx
	type pair struct {
		es *index.EventSummary
	}
	summaries := make([]*index.EventSummary, 0, len(ids))
	for _, id := range ids {
		if es, ok := idx.Events[id]; ok {
			summaries = append(summaries, es)
		}
	}
	sort.Slice(summaries, func(i, j int) bool { return summaries[i].Year < summaries[j].Year })

	result := make([]*renderedEvent, 0, len(summaries))
	for _, es := range summaries {
		offset, ok := idx.EventOffset[es.Id]
		if !ok {
			result = append(result, &renderedEvent{Summary: es, Nodes: map[string]string{"type": es.EventType}})
			continue
		}
		nodes, err := model.DecodeEventNodes(idx.File, offset)
		if err != nil {
			nodes = map[string]string{"type": es.EventType}
		}
		// Merge plus-file event fields (e.g. new_job, old_job) if available.
		if idx.PlusFile != "" {
			if plusOffset, ok := idx.EventPlusOffset[es.Id]; ok {
				if plusNodes, err := model.DecodeEventNodes(idx.PlusFile, plusOffset); err == nil {
					for k, v := range plusNodes {
						if _, exists := nodes[k]; !exists {
							nodes[k] = v
						}
					}
				}
			}
		}
		result = append(result, &renderedEvent{Summary: es, Nodes: nodes})
	}
	return result
}

// mergeHf copies non-zero plus fields into the base HF struct.
func mergeHf(base, plus *model.HistoricalFigure) {
	if plus.Race != "" {
		base.Race = plus.Race
	}
	if plus.Sex != 0 {
		base.Sex = plus.Sex
	}
}

func pathInt(r *http.Request, key string) int {
	v := mux.Vars(r)[key]
	n, _ := strconv.Atoi(v)
	return n
}

func (srv *DfServer) render(w http.ResponseWriter, name string, data any) {
	if err := srv.templates.ExecuteTemplate(w, name, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
