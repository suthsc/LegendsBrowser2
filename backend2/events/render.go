package events

import (
	"fmt"
	"html/template"
	"log"
	"sort"
	"strconv"
	"strings"

	"github.com/robertjanetzko/LegendsBrowser2/backend2/index"
	"github.com/robertjanetzko/LegendsBrowser2/backend2/model"
)

// Render converts a flat event node map (from DecodeEventNodes) into a
// human-readable HTML sentence. Unknown event types get a generic fallback.
func Render(nodes map[string]string, idx *index.WorldIndex) template.HTML {
	c := NewContext(idx)
	t := nodes["type"]
	var s string
	switch t {
	case "created site":
		s = renderCreatedSite(nodes, c)
	case "add hf entity link":
		s = renderAddHfEntityLink(nodes, c)
	case "remove hf entity link":
		s = renderRemoveHfEntityLink(nodes, c)
	case "change hf state":
		s = renderChangeHfState(nodes, c)
	case "hf simple battle event":
		s = renderHfSimpleBattleEvent(nodes, c)
	case "hf died":
		s = renderHfDied(nodes, c)
	case "artifact created":
		s = renderArtifactCreated(nodes, c)
	case "artifact possessed":
		s = renderArtifactPossessed(nodes, c)
	case "artifact stored":
		s = renderArtifactStored(nodes, c)
	case "entity created":
		s = renderEntityCreated(nodes, c)
	case "hf travel":
		s = renderHfTravel(nodes, c)
	case "assume identity":
		s = renderAssumeIdentity(nodes, c)
	case "change hf job":
		s = renderChangeHfJob(nodes, c)
	case "destroyed site":
		s = renderDestroyedSite(nodes, c)
	case "attacked site":
		s = renderAttackedSite(nodes, c)
	case "hf attacked site":
		s = renderHfAttackedSite(nodes, c)
	case "hf destroyed site":
		s = renderHfDestroyedSite(nodes, c)
	case "written content composed":
		s = renderWrittenContentComposed(nodes, c)
	case "competition":
		s = renderCompetition(nodes, c)
	case "ceremony", "performance", "procession":
		s = occasionBase(intNode(nodes, "civ_id"), intNode(nodes, "site_id"),
			intNode(nodes, "occasion_id"), intNode(nodes, "schedule_id"), c) +
			renderFeatures(intNode(nodes, "civ_id"), intNode(nodes, "occasion_id"),
				intNode(nodes, "schedule_id"), c)
	case "creature devoured":
		s = renderCreatureDevoured(nodes, c)
	case "hf died in entity conflict":
		s = c.hf(intNode(nodes, "hfid")) + " died in conflict"
	case "site taken over":
		s = c.siteCiv(intNode(nodes, "site_civ_id"), intNode(nodes, "defender_civ_id")) +
			" lost " + c.site(intNode(nodes, "site_id"), "") +
			" to " + c.entity(intNode(nodes, "attacker_civ_id"))
	case "hf wounded":
		s = c.hf(intNode(nodes, "woundee_hfid")) + " was wounded by " + c.hf(intNode(nodes, "wounder_hfid")) +
			c.location(intNode(nodes, "site_id"), " in", intNode(nodes, "subregion_id"), " in")
	case "add hf hf link":
		s = renderAddHfHfLink(nodes, c)
	case "add hf site link":
		s = renderAddHfSiteLink(nodes, c)
	case "remove hf site link":
		s = renderRemoveHfSiteLink(nodes, c)
	case "hf convicted":
		s = renderHfConvicted(nodes, c)
	case "hf reunion":
		s = renderHfReunion(nodes, c)
	case "gamble":
		s = renderGamble(nodes, c)
	case "remove hf hf link":
		s = renderRemoveHfHfLink(nodes, c)
	case "hfs formed reputation relationship":
		s = renderHfsFormedReputationRelationship(nodes, c)
	case "field battle":
		s = renderFieldBattle(nodes, c)
	case "entity alliance formed":
		s = renderEntityAllianceFormed(nodes, c)
	case "reclaim site":
		s = renderReclaimSite(nodes, c)
	case "artifact claim formed":
		s = renderArtifactClaimFormed(nodes, c)
	case "created world construction":
		s = renderCreatedWorldConstruction(nodes, c)
	case "entity persecuted":
		s = renderEntityPersecuted(nodes, c)
	case "entity relocate":
		s = renderEntityRelocate(nodes, c)
	case "entity primary criminals":
		s = renderEntityPrimaryCriminals(nodes, c)
	case "failed intrigue corruption":
		s = renderFailedIntrigueCorruption(nodes, c)
	case "building profile acquired":
		s = renderBuildingProfileAcquired(nodes, c)
	case "hfs formed intrigue relationship":
		s = renderHfsFormedIntrigueRelationship(nodes, c)
	case "new site leader":
		s = renderNewSiteLeader(nodes, c)
	case "razed structure":
		s = renderRazedStructure(nodes, c)
	case "replaced structure":
		s = renderReplacedStructure(nodes, c)
	case "trade":
		s = renderTrade(nodes, c)
	case "first contact":
		s = c.entity(intNode(nodes, "contactor_enid")) + " made first contact with " + c.entity(intNode(nodes, "contacted_enid")) +
			c.site(intNode(nodes, "site_id"), " at")
	case "created structure":
		s = c.siteCiv(intNode(nodes, "site_civ_id"), intNode(nodes, "civ_id")) + " constructed a structure" + c.site(intNode(nodes, "site_id"), " in")
	case "site died":
		s = c.siteCiv(intNode(nodes, "site_civ_id"), intNode(nodes, "civ_id")) + " abandoned the settlement of " + c.site(intNode(nodes, "site_id"), "")
	case "body abused":
		s = "a body was abused" + c.site(intNode(nodes, "site_id"), " in")
	case "hf abducted":
		s = c.hf(intNode(nodes, "target_hfid")) + " was abducted" + c.location(intNode(nodes, "site_id"), " from", intNode(nodes, "subregion_id"), " from") +
			" by " + c.hf(intNode(nodes, "snatcher_hfid"))
	case "entity law":
		s = c.hf(intNode(nodes, "hist_figure_id")) + " changed laws for " + c.entity(intNode(nodes, "entity_id"))
	case "diplomat lost":
		s = c.entity(intNode(nodes, "entity")) + " lost a diplomat in " + c.site(intNode(nodes, "site_id"), "")
	case "hf confronted":
		s = c.hf(intNode(nodes, "hfid")) + " aroused suspicion" + c.location(intNode(nodes, "site_id"), " in", intNode(nodes, "subregion_id"), " in")
	case "hf act on building":
		s = c.hf(intNode(nodes, "hfid")) + " acted in " + c.site(intNode(nodes, "site_id"), "")
	case "masterpiece created":
		s = c.hf(intNode(nodes, "hfid")) + " created a masterpiece" + c.site(intNode(nodes, "site_id"), " in")
	case "item stolen":
		s = renderItemStolen(nodes, c)
	case "hf profaned structure":
		s = c.hf(intNode(nodes, "hist_fig_id")) + " profaned a structure" + c.site(intNode(nodes, "site_id"), " in")
	case "hf does interaction":
		s = c.hf(intNode(nodes, "doer_hfid")) + " did something to " + c.hf(intNode(nodes, "target_hfid"))
	case "change hf body state":
		s = c.hf(intNode(nodes, "hfid")) + " was entombed" + c.site(intNode(nodes, "site_id"), " in")
	case "artifact lost":
		s = c.artifact(intNode(nodes, "artifact_id")) + " was lost" +
			c.location(intNode(nodes, "site_id"), " in", intNode(nodes, "subregion_id"), " in")
	case "hf new pet":
		s = c.hf(intNode(nodes, "group_hfid")) + " tamed " + articled(nodes["pets"]) +
			c.location(intNode(nodes, "site_id"), " of", intNode(nodes, "subregion_id"), " of")
	case "create entity position":
		s = renderCreateEntityPosition(nodes, c)
	case "hf relationship denied":
		s = renderHfRelationshipDenied(nodes, c)
	case "hf recruited unit type for entity":
		s = renderHfRecruitedUnitTypeForEntity(nodes, c)
	case "hf preach":
		s = renderHfPreach(nodes, c)
	case "hf performed horrible experiments":
		s = c.hf(intNode(nodes, "group_hfid")) + " performed horrible experiments" +
			c.location(intNode(nodes, "site_id"), " in", intNode(nodes, "subregion_id"), " in")
	case "hf revived":
		s = renderHfRevived(nodes, c)
	case "plundered site":
		s = c.entity(intNode(nodes, "attacker_civ_id")) + " defeated " +
			c.siteCiv(intNode(nodes, "site_civ_id"), intNode(nodes, "defender_civ_id")) +
			" and pillaged " + c.site(intNode(nodes, "site_id"), "")
	default:
		s = renderGeneric(nodes, c)
	}
	return template.HTML(s + ".")
}

func renderCreatedSite(n map[string]string, c *Context) string {
	residentCivId := intNode(n, "resident_civ_id")
	builderHfid := intNode(n, "builder_hfid")
	siteId := intNode(n, "site_id")
	siteCivId := intNode(n, "site_civ_id")
	civId := intNode(n, "civ_id")

	f := ifStr(residentCivId != -1, " for "+c.entity(residentCivId), "")
	if builderHfid != -1 {
		return c.hf(builderHfid) + " created " + c.site(siteId, "") + f
	}
	return c.siteCiv(siteCivId, civId) + " founded " + c.site(siteId, "") + f
}

func renderAddHfEntityLink(n map[string]string, c *Context) string {
	h := c.hf(intNode(n, "hfid"))
	e := c.entity(intNode(n, "civ_id"))
	link := n["link"]
	appointer := intNode(n, "appointer_hfid")
	if appointer != -1 {
		e += ", appointed by " + c.hf(appointer)
	}
	switch link {
	case "enemy":
		return h + " became an enemy of " + e
	case "member":
		return h + " became a member of " + e
	case "position":
		return h + " took a position in " + e
	case "prisoner":
		return h + " was imprisoned by " + e
	case "slave":
		return h + " was enslaved by " + e
	case "squad":
		return h + " became a soldier of " + e
	}
	return h + " became affiliated with " + e
}

func renderRemoveHfEntityLink(n map[string]string, c *Context) string {
	h := c.hf(intNode(n, "hfid"))
	civ := c.entity(intNode(n, "civ_id"))
	switch n["link"] {
	case "member":
		return h + " left " + civ
	case "position":
		return h + " ceased holding a position in " + civ
	case "prisoner":
		return h + " escaped from the prisons of " + civ
	case "slave":
		return h + " escaped from the slavery of " + civ
	}
	return h + " left " + civ
}

func renderChangeHfState(n map[string]string, c *Context) string {
	hf := c.hf(intNode(n, "hfid"))
	siteId := intNode(n, "site_id")
	regionId := intNode(n, "subregion_id")
	state := n["state"]
	mood := n["mood"]
	reason := n["reason"]

	r := ""
	switch reason {
	case "be_with_master":
		r = " in order to be with the master"
	case "conviction_exile", "exiled_after_conviction":
		r = " after being exiled following a criminal conviction"
	case "failed_mood":
		r = " after failing to create an artifact"
	case "gather_information":
		r = " to gather information"
	case "great_deal_of_stress":
		r = " after a great deal of stress"
	case "lack_of_sleep":
		r = " due to lack of sleep"
	case "on_a_pilgrimage":
		r = " on a pilgrimage"
	case "scholarship":
		r = " in order to pursue scholarship"
	}

	loc := c.location(siteId, "", regionId, "")

	switch state {
	case "refugee":
		return hf + " fled " + c.location(siteId, "to", regionId, "into")
	case "settled", "settler":
		switch reason {
		case "be_with_master", "scholarship":
			return hf + " moved to study " + c.site(siteId, "in") + r
		case "flight":
			return hf + " fled " + c.site(siteId, "to")
		case "conviction_exile", "exiled_after_conviction":
			return hf + " departed " + c.site(siteId, "to") + r
		default:
			return hf + " settled " + loc
		}
	case "visiting", "visitor":
		return hf + " visited " + c.site(siteId, "in") + r
	case "wandering", "wanderer":
		if regionId != -1 {
			return hf + " began wandering " + c.region(regionId)
		}
		return hf + " began wandering the wilds"
	}

	switch mood {
	case "berserk":
		return hf + " went berserk " + c.site(siteId, "in") + r
	case "catatonic":
		return hf + " stopped responding to the outside world " + c.site(siteId, "in") + r
	case "fell":
		return hf + " was taken by a fell mood " + c.site(siteId, "in") + r
	case "fey":
		return hf + " was taken by a fey mood " + c.site(siteId, "in") + r
	case "insane":
		return hf + " became crazed " + c.site(siteId, "in") + r
	case "macabre":
		return hf + " began to skulk and brood " + c.site(siteId, "in") + r
	case "melancholy":
		return hf + " was stricken by melancholy " + c.site(siteId, "in") + r
	case "possessed":
		return hf + " was possessed " + c.site(siteId, "in") + r
	case "secretive":
		return hf + " withdrew from society " + c.site(siteId, "in") + r
	}
	return hf + " changed state" + ifStr(loc != "", " in "+loc, "")
}

func renderHfSimpleBattleEvent(n map[string]string, c *Context) string {
	g1 := c.hf(intNode(n, "group_1_hfid"))
	g2 := c.hf(intNode(n, "group_2_hfid"))
	loc := c.location(intNode(n, "site_id"), " in", intNode(n, "subregion_id"), " in")
	switch n["subtype"] {
	case "ambushed":
		return g1 + " ambushed " + g2 + loc
	case "attacked":
		return g1 + " attacked " + g2 + loc
	case "confront":
		return g1 + " confronted " + g2 + loc
	case "corner":
		return g1 + " cornered " + g2 + loc
	case "got_into_a_brawl":
		return g1 + " got into a brawl with " + g2 + loc
	case "happen_upon":
		return g1 + " happened upon " + g2 + loc
	case "scuffle":
		return g1 + " fought with " + g2 + loc
	case "subdued":
		return g1 + " fought with and subdued " + g2 + loc
	case "surprised":
		return g1 + " surprised " + g2 + loc
	case "two_lost_after_giving_wounds":
		return g2 + " was forced to retreat from " + g1 + " despite the latter's wounds" + loc
	case "two_lost_after_mutual_wounds":
		return g2 + " eventually prevailed and " + g1 + " was forced to make a hasty escape" + loc
	case "two_lost_after_receiving_wounds":
		return g2 + " managed to escape from " + g1 + "'s onslaught" + loc
	}
	return g1 + " attacked " + g2 + loc
}

func renderHfDied(n map[string]string, c *Context) string {
	hf := c.hf(intNode(n, "hfid"))
	loc := c.location(intNode(n, "site_id"), " in", intNode(n, "subregion_id"), " in")
	slayer := ""
	if slayerId := intNode(n, "slayer_hfid"); slayerId != -1 {
		slayer = " by " + c.hf(slayerId)
	}
	cause := n["cause"]
	switch cause {
	case "behead", "exec_beheaded":
		return hf + " was beheaded" + slayer + loc
	case "bleed", "blood":
		return hf + " bled to death, slain by " + slayer + loc
	case "blood_drained", "drain_blood":
		return hf + " was drained of blood by " + slayer + loc
	case "burn_alive", "exec_burned_alive":
		return hf + " was burned alive" + slayer + loc
	case "bury_alive", "exec_buried_alive":
		return hf + " was buried alive" + slayer + loc
	case "chasm":
		return hf + " fell into a deep chasm" + loc
	case "collision", "obstacle":
		return hf + " died after colliding with an obstacle" + slayer + loc
	case "crucify", "exec_crucified":
		return hf + " was crucified" + slayer + loc
	case "crushed_bridge", "drawbridge":
		return hf + " was crushed by a drawbridge" + loc
	case "drown":
		return hf + " drowned" + loc
	case "drown_alt", "exec_drowned":
		return hf + " was drowned" + slayer + loc
	case "encase_ice", "freezing_water":
		return hf + " was encased in ice" + loc
	case "exec_generic", "execution_generic":
		return hf + " was executed" + slayer + loc
	case "feed_to_beasts", "exec_fed_to_beasts":
		return hf + " was fed to beasts" + slayer + loc
	case "hack_to_pieces", "exec_hacked_to_pieces":
		return hf + " was hacked to pieces" + slayer + loc
	case "hunger":
		return hf + " starved" + loc
	case "infection":
		return hf + " succumbed to infection" + loc
	case "melt":
		return hf + " melted" + loc
	case "murder", "murdered":
		return hf + " was murdered" + slayer + loc
	case "old_age":
		return hf + " died of old age" + loc
	case "put_to_rest", "memorialize":
		return hf + " was put to rest" + loc
	case "shot":
		return hf + " was shot and killed" + slayer + loc
	case "slaughter", "slaughtered":
		return hf + " was slaughtered" + slayer + loc
	case "struck", "struck_down":
		return hf + " was struck down" + slayer + loc
	case "suffocate", "air":
		return hf + " suffocated" + slayer + loc
	case "thirst":
		return hf + " died of thirst" + loc
	case "trap":
		return hf + " was killed by a trap" + loc
	}
	if slayer != "" {
		return hf + " died" + slayer + loc
	}
	return hf + " died" + loc
}

func renderArtifactCreated(n map[string]string, c *Context) string {
	a := c.artifact(intNode(n, "artifact_id"))
	h := c.hf(intNode(n, "hist_figure_id"))
	s := c.site(intNode(n, "site_id"), " in")
	if n["name_only"] == "" || n["name_only"] == "false" {
		return h + " created " + a + s
	}
	return a + " received its name" + s + " from " + h
}

func renderArtifactPossessed(n map[string]string, c *Context) string {
	a := c.artifact(intNode(n, "artifact_id"))
	h := c.hf(intNode(n, "hist_figure_id"))
	w := ""
	if regionId := intNode(n, "subregion_id"); regionId != -1 {
		w = c.region(regionId)
	}
	if siteId := intNode(n, "site_id"); siteId != -1 {
		w = c.site(siteId, "")
	}
	loc := ifStr(w != "", " in "+w, "")
	return fmt.Sprintf("%s was claimed%s by %s", a, loc, h)
}

func renderArtifactStored(n map[string]string, c *Context) string {
	a := c.artifact(intNode(n, "artifact_id"))
	site := c.site(intNode(n, "site_id"), "")
	if hfid := intNode(n, "hist_figure_id"); hfid != -1 {
		return c.hf(hfid) + " stored " + a + " in " + site
	}
	return a + " was stored in " + site
}

func renderEntityCreated(n map[string]string, c *Context) string {
	e := c.entity(intNode(n, "entity_id"))
	site := c.site(intNode(n, "site_id"), " in")
	if creatorId := intNode(n, "creator_hfid"); creatorId != -1 {
		return c.hf(creatorId) + " formed " + e + site
	}
	return e + " formed" + site
}

func renderHfTravel(n map[string]string, c *Context) string {
	// group_hfid is stored as a single value in our node map
	hfid := intNode(n, "group_hfid")
	hf := c.hf(hfid)
	ret := n["return"]
	movement := ifStr(ret == "true" || ret == "1", " returned", " made a journey")
	return hf + movement + c.location(intNode(n, "site_id"), " to", intNode(n, "subregion_id"), " to")
}

func renderAssumeIdentity(n map[string]string, c *Context) string {
	h := c.hf(intNode(n, "trickster_hfid"))
	identity := fmt.Sprintf("identity #%d", intNode(n, "identity_id"))
	targetEnid := intNode(n, "target_enid")
	if targetEnid == -1 {
		return fmt.Sprintf(`%s assumed the identity "%s"`, h, identity)
	}
	return fmt.Sprintf(`%s fooled %s by assuming the identity "%s"`, h, c.entity(targetEnid), identity)
}

func renderChangeHfJob(n map[string]string, c *Context) string {
	hf := c.hf(intNode(n, "hfid"))
	oldJob := n["old_job"]
	newJob := n["new_job"]
	loc := c.location(intNode(n, "site_id"), " in", intNode(n, "subregion_id"), " in")

	oldJobStr := strings.ReplaceAll(oldJob, "_", " ")
	newJobStr := strings.ReplaceAll(newJob, "_", " ")

	if oldJob == "" && newJob == "" {
		return hf + " became an unknown occupation" + loc
	} else if oldJob == "standard" || oldJob == "" {
		return hf + " became " + articled(newJobStr) + loc
	} else if newJob == "standard" || newJob == "" {
		return hf + " stopped being " + articled(oldJobStr) + loc
	}
	return hf + " gave up being " + articled(oldJobStr) + " to become " + articled(newJobStr) + loc
}

func renderHfAttackedSite(n map[string]string, c *Context) string {
	return c.hf(intNode(n, "attacker_hfid")) + " attacked " +
		c.siteCiv(intNode(n, "site_civ_id"), intNode(n, "defender_civ_id")) +
		c.site(intNode(n, "site_id"), " at")
}

func renderHfDestroyedSite(n map[string]string, c *Context) string {
	return c.hf(intNode(n, "attacker_hfid")) + " routed " +
		c.siteCiv(intNode(n, "site_civ_id"), intNode(n, "defender_civ_id")) +
		" and destroyed " + c.site(intNode(n, "site_id"), "")
}

func renderDestroyedSite(n map[string]string, c *Context) string {
	return c.entity(intNode(n, "attacker_civ_id")) + " defeated " +
		c.siteCiv(intNode(n, "site_civ_id"), intNode(n, "defender_civ_id")) +
		" and destroyed " + c.site(intNode(n, "site_id"), "")
}

func renderAttackedSite(n map[string]string, c *Context) string {
	return c.entity(intNode(n, "attacker_civ_id")) + " attacked " +
		c.siteCiv(intNode(n, "site_civ_id"), intNode(n, "defender_civ_id")) +
		" at " + c.site(intNode(n, "site_id"), "")
}

func renderAddHfHfLink(n map[string]string, c *Context) string {
	h := c.hf(intNode(n, "hf"))
	t := c.hf(intNode(n, "hf_target"))
	switch n["link_type"] {
	case "apprentice":
		return h + " became the master of " + t
	case "deity":
		return h + " began worshipping " + t
	case "lover":
		return h + " and " + t + " became lovers"
	case "master":
		return h + " began an apprenticeship under " + t
	case "pet_owner":
		return t + " became the owner of " + h
	case "prisoner":
		return h + " imprisoned " + t
	case "spouse":
		return h + " married " + t
	}
	return h + " formed a link with " + t
}

func renderItemStolen(n map[string]string, c *Context) string {
	mat := n["mat"]
	itemType := n["item_type"]
	item := "an item"
	if mat != "" || itemType != "" {
		item = articled(strings.TrimSpace(mat + " " + itemType))
	}

	siteId := intNode(n, "site_id")
	if siteId == -1 {
		siteId = intNode(n, "site")
	}
	thief := c.hf(intNode(n, "histfig"))
	stash := intNode(n, "stash_site")

	switch n["theft_method"] {
	case "confiscated":
		return item + " was confiscated by " + thief + c.location(siteId, " in", -1, "")
	case "looted":
		return item + " was looted" + c.location(siteId, " from", -1, "") + " by " + thief
	case "recovered":
		return item + " was recovered by " + thief + c.location(siteId, " in", -1, "")
	}
	s := item + " was stolen" + c.location(siteId, " from", -1, "") + " by " + thief
	if stash != -1 {
		s += " and brought" + c.site(stash, " to")
	}
	return s
}

func renderCompetition(n map[string]string, c *Context) string {
	civId := intNode(n, "civ_id")
	occasionId := intNode(n, "occasion_id")
	scheduleId := intNode(n, "schedule_id")
	winnerHfid := intNode(n, "winner_hfid")

	s := occasionBase(civId, intNode(n, "site_id"), occasionId, scheduleId, c)

	var competitors []string
	for _, part := range strings.Split(n["competitor_hfid"], ",") {
		part = strings.TrimSpace(part)
		if id, err := strconv.Atoi(part); err == nil && id >= 0 {
			competitors = append(competitors, c.hf(id))
		}
	}
	if len(competitors) > 0 {
		verb := "was"
		if len(competitors) > 1 {
			verb = "were"
		}
		s += ". Competing " + verb + " " + andList(competitors)
	}
	if winnerHfid >= 0 {
		s += ". " + c.hf(winnerHfid) + " was the victor"
	}
	return s
}

// occasionBase builds the shared opening clause for competition/ceremony/performance/procession events.
func occasionBase(civId, siteId, occasionId, scheduleId int, c *Context) string {
	sType := "event"
	if byOcc, ok := c.Idx.EntityScheduleType[civId]; ok {
		if bySchedule, ok := byOcc[occasionId]; ok {
			if t, ok := bySchedule[scheduleId]; ok {
				sType = strings.ReplaceAll(t, "_", " ")
			}
		}
	}
	oName := ""
	if occasions, ok := c.Idx.EntityOccasionName[civId]; ok {
		oName = occasions[occasionId]
	}
	s := c.entity(civId) + " held a " + sType + c.location(siteId, " in", -1, "")
	if oName != "" {
		s += " as part of " + oName
	}
	return s
}

// renderFeatures builds the feature clause ". The event features X, Y, and Z".
func renderFeatures(civId, occasionId, scheduleId int, c *Context) string {
	feats, ok := c.Idx.EntityScheduleFeatures[civId]
	if !ok {
		return ""
	}
	byOcc, ok := feats[occasionId]
	if !ok {
		return ""
	}
	list, ok := byOcc[scheduleId]
	if !ok || len(list) == 0 {
		return ""
	}
	var parts []string
	for _, f := range list {
		parts = append(parts, renderFeature(f, c))
	}
	return ". The event features " + andList(parts)
}

func renderFeature(f index.ScheduleFeature, c *Context) string {
	switch f.Type {
	case "storytelling":
		if f.Ref >= 0 {
			if offset, ok := c.Idx.EventOffset[f.Ref]; ok {
				if nodes, err := model.DecodeEventNodes(c.Idx.File, offset); err == nil {
					year := intNode(nodes, "year")
					evText := strings.TrimSuffix(string(Render(nodes, c.Idx)), ".")
					return "a telling of the story of " + evText +
						" in " + dfTime(year, nodes["seconds72"])
				}
			}
		}
		return "a story recital"
	case "musical_performance":
		if f.Ref >= 0 {
			if name, ok := c.Idx.MusicalFormName[f.Ref]; ok {
				return "a performance of " + name
			}
		}
		return "a musical performance"
	case "dance_performance":
		if f.Ref >= 0 {
			if name, ok := c.Idx.DanceFormName[f.Ref]; ok {
				return "a performance of " + name
			}
		}
		return "a dance performance"
	case "poetry_recital":
		if f.Ref >= 0 {
			if name, ok := c.Idx.PoeticFormName[f.Ref]; ok {
				return "a recital of " + name
			}
		}
		return "a poetry recital"
	case "images":
		if f.Ref >= 0 {
			return "images of " + c.hf(f.Ref)
		}
		return "images"
	case "incense_burning":
		return "incense"
	default:
		return strings.ReplaceAll(f.Type, "_", " ")
	}
}

func renderCreatureDevoured(n map[string]string, c *Context) string {
	siteId := intNode(n, "site_id")
	if siteId == -1 {
		siteId = intNode(n, "site")
	}
	victim := intNode(n, "victim")
	var prey string
	if victim >= 0 {
		prey = c.hf(victim)
	} else if r := n["race"]; r != "" {
		prey = articled(strings.ReplaceAll(r, "_", " "))
	} else {
		prey = "a creature"
	}
	s := c.hf(intNode(n, "eater")) + " devoured " + prey
	if entityId := intNode(n, "entity"); entityId >= 0 {
		s += " of " + c.entity(entityId)
	}
	return s + c.location(siteId, " in", -1, "")
}

// dfTime returns "the [season] of [year]" or just "[year]" when seconds <= 0.
func dfTime(year int, secs string) string {
	s, _ := strconv.Atoi(secs)
	if s <= 0 {
		return fmt.Sprintf("%d", year)
	}
	return "the " + dfSeason(s) + " of " + fmt.Sprintf("%d", year)
}

func dfSeason(seconds int) string {
	month := seconds % 100800
	season := seconds % 403200
	if season < 100800 {
		if month < 33600 {
			return "early spring"
		} else if month < 67200 {
			return "mid spring"
		}
		return "late spring"
	} else if season < 201600 {
		if month < 33600 {
			return "early summer"
		} else if month < 67200 {
			return "mid summer"
		}
		return "late summer"
	} else if season < 302400 {
		if month < 33600 {
			return "early autumn"
		} else if month < 67200 {
			return "mid autumn"
		}
		return "late autumn"
	}
	if month < 33600 {
		return "early winter"
	} else if month < 67200 {
		return "mid winter"
	}
	return "late winter"
}

func renderWrittenContentComposed(n map[string]string, c *Context) string {
	return c.writtenContent(intNode(n, "wc_id")) +
		" was authored by " + c.hf(intNode(n, "hist_figure_id")) +
		c.location(intNode(n, "site_id"), " in", intNode(n, "subregion_id"), " in")
}

// articled prepends "a" or "an" to a word.
func articled(s string) string {
	if s == "" {
		return s
	}
	switch s[0] {
	case 'a', 'e', 'i', 'o', 'u', 'A', 'E', 'I', 'O', 'U':
		return "an " + s
	}
	return "a " + s
}

func renderCreateEntityPosition(n map[string]string, c *Context) string {
	civ := intNode(n, "civ")
	siteCiv := intNode(n, "site_civ")
	histfig := intNode(n, "histfig")
	position := n["position"]

	e := c.entity(civ)
	if siteCiv != -1 && siteCiv != civ {
		e = c.entity(siteCiv) + " of " + e
	}
	var subject string
	if histfig != -1 {
		subject = c.hf(histfig) + " of " + e
	} else {
		subject = "members of " + e
	}
	switch n["reason"] {
	case "as_a_matter_of_course":
		return subject + " created the position of " + position + " as a matter of course"
	case "collaboration":
		return subject + " collaborated to create the position of " + position
	case "force_of_argument":
		return subject + " created the position of " + position + " through force of argument"
	case "threat_of_violence":
		return subject + " compelled the creation of the position of " + position + " with threats of violence"
	case "wave_of_popular_support":
		return subject + " created the position of " + position + ", pushed by a wave of popular support"
	}
	return subject + " created the position of " + position
}

func renderHfRelationshipDenied(n map[string]string, c *Context) string {
	r := c.hf(intNode(n, "seeker_hfid"))
	switch n["relationship"] {
	case "apprentice":
		r += " was denied an apprenticeship under "
	default:
		r += " was denied a relationship with "
	}
	r += c.hf(intNode(n, "target_hfid"))
	reasonId := intNode(n, "reason_id")
	targetHfid := intNode(n, "target_hfid")
	switch n["reason"] {
	case "jealousy":
		if reasonId != targetHfid {
			r += " due to " + c.hf(reasonId) + "'s jealousy"
		} else {
			r += " due to the latter's jealousy"
		}
	case "prefers working alone":
		if reasonId != targetHfid {
			r += " as " + c.hf(reasonId) + " prefers to work alone"
		} else {
			r += " as the latter prefers to work alone"
		}
	}
	return r
}

func renderHfRecruitedUnitTypeForEntity(n map[string]string, c *Context) string {
	unitType := strings.ReplaceAll(n["unit_type"], "_", " ")
	return c.hf(intNode(n, "hfid")) + " recruited " + unitType + "s into " +
		c.entity(intNode(n, "entity_id")) +
		c.location(intNode(n, "site_id"), " in", intNode(n, "subregion_id"), " in")
}

func renderHfPreach(n map[string]string, c *Context) string {
	topic := ""
	switch n["topic"] {
	case "entity 1 should love entity 2":
		topic = ", urging love to be shown to "
	case "set entity 1 against entity 2":
		topic = ", inveighing against "
	}
	return c.hf(intNode(n, "speaker_hfid")) + " preached to " + c.entity(intNode(n, "entity_1")) +
		topic + c.entity(intNode(n, "entity_2")) + c.site(intNode(n, "site_hfid"), " in")
}

func renderHfRevived(n map[string]string, c *Context) string {
	r := c.hf(intNode(n, "hfid"))
	actorHfid := intNode(n, "actor_hfid")
	if actorHfid != -1 {
		if n["disturbance"] == "true" {
			r += " was disturbed from eternal rest by " + c.hf(actorHfid)
		} else {
			r += " was brought back from the dead by " + c.hf(actorHfid)
		}
	} else {
		r += " came back from the dead"
	}
	ghost := n["ghost"]
	if ghost == "" || ghost == "unknown" {
		ghost = "undead"
	}
	if n["raised_before"] == "true" {
		r += " once more, this time"
	}
	return r + " as " + articled(ghost) + c.location(intNode(n, "site_id"), " in", intNode(n, "subregion_id"), " in")
}

// field sets used by renderGeneric to resolve links for unhandled event types.
var genericHfFields = map[string]bool{
	"hfid": true, "histfig": true, "hf": true, "hf_target": true,
	"group_1_hfid": true, "group_2_hfid": true,
	"gambler_hfid": true, "convicted_hfid": true,
	"slayer_hfid": true, "attacker_hfid": true, "defender_hfid": true,
	"woundee_hfid": true, "wounder_hfid": true,
	"target_hfid": true, "snatcher_hfid": true,
}
var genericSiteFields = map[string]bool{
	"site_id": true, "site": true,
}
var genericEntityFields = map[string]bool{
	"civ_id": true, "civ": true, "entity_id": true, "entity": true,
}

// renderGeneric produces a fallback for unhandled event types. It logs the
// event fields to stderr and appends linked HF/site/entity context to the HTML
// so users can navigate to involved objects even without a proper render.
func renderGeneric(n map[string]string, c *Context) string {
	t := n["type"]
	if t == "" {
		t = "unknown event"
	}

	// Log for diagnostics — helps identify unhandled types and their fields.
	keys := make([]string, 0, len(n))
	for k := range n {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var fieldParts []string
	for _, k := range keys {
		if v := n[k]; v != "" {
			fieldParts = append(fieldParts, k+"="+v)
		}
	}
	log.Printf("unhandled event type=%q %s", t, strings.Join(fieldParts, " "))

	label := strings.Title(strings.ReplaceAll(t, "_", " "))

	// Collect linked context for any recognised id fields.
	seen := map[string]bool{}
	var parts []string
	for _, k := range keys {
		v := n[k]
		if v == "" || k == "type" || k == "year" || k == "seconds72" {
			continue
		}
		// Handle comma-separated multi-values (e.g. group_2_hfid).
		for _, tok := range strings.Split(v, ",") {
			tok = strings.TrimSpace(tok)
			id, err := strconv.Atoi(tok)
			if err != nil || id < 0 {
				continue
			}
			key := k + ":" + tok
			if seen[key] {
				continue
			}
			seen[key] = true
			switch {
			case genericHfFields[k]:
				parts = append(parts, c.hf(id))
			case genericSiteFields[k]:
				parts = append(parts, c.site(id, ""))
			case genericEntityFields[k]:
				parts = append(parts, c.entity(id))
			}
		}
	}
	if len(parts) > 0 {
		return label + " [" + strings.Join(parts, ", ") + "]"
	}
	return label
}

func renderRemoveHfSiteLink(n map[string]string, c *Context) string {
	hf := c.hf(intNode(n, "histfig"))
	siteId := intNode(n, "site")
	structId := intNode(n, "structure")
	civId := intNode(n, "civ")
	linkType := n["link_type"]

	structDisplay := ""
	if structId >= 0 {
		if structs, ok := c.Idx.SiteStructure[siteId]; ok {
			if ss, ok := structs[structId]; ok {
				structDisplay = strings.Title(ss.Name)
				if civId >= 0 {
					structDisplay += " of " + c.entity(civId)
				}
			}
		}
	}

	switch linkType {
	case "occupation":
		if structDisplay != "" {
			return hf + " stopped working at " + structDisplay + c.site(siteId, " in")
		}
		return hf + " stopped working" + c.site(siteId, " in")
	case "seat_of_power":
		if structDisplay != "" {
			return hf + " no longer ruled from " + structDisplay + c.site(siteId, " in")
		}
		return hf + " lost their seat of power" + c.site(siteId, " in")
	}
	return hf + " severed a link to" + c.site(siteId, " ")
}

func renderHfReunion(n map[string]string, c *Context) string {
	h := c.hf(intNode(n, "group_1_hfid"))
	siteId := intNode(n, "site_id")
	regionId := intNode(n, "subregion_id")

	var others []string
	for _, idStr := range strings.Split(n["group_2_hfid"], ",") {
		idStr = strings.TrimSpace(idStr)
		if id, err := strconv.Atoi(idStr); err == nil && id >= 0 {
			others = append(others, c.hf(id))
		}
	}
	who := andList(others)
	if who == "" {
		who = "others"
	}
	return h + " was reunited with " + who + c.location(siteId, " in", regionId, " in")
}

func renderGamble(n map[string]string, c *Context) string {
	hf := c.hf(intNode(n, "gambler_hfid"))
	siteId := intNode(n, "site_id")
	structId := intNode(n, "structure_id")
	oldAcc := intNode(n, "old_account")
	newAcc := intNode(n, "new_account")

	outcome := "gambled"
	if oldAcc != -1 && newAcc != -1 {
		if newAcc > oldAcc {
			outcome = "did well gambling"
		} else if newAcc < oldAcc {
			outcome = "did poorly gambling"
		} else {
			outcome = "broke even gambling"
		}
	}

	s := hf + " " + outcome + c.site(siteId, " in")
	if structId >= 0 {
		if structs, ok := c.Idx.SiteStructure[siteId]; ok {
			if ss, ok := structs[structId]; ok {
				s += " at " + strings.Title(ss.Name)
			}
		}
	}
	return s
}

func renderHfConvicted(n map[string]string, c *Context) string {
	convicted := c.hf(intNode(n, "convicted_hfid"))
	enid := intNode(n, "convicter_enid")
	crime := strings.ReplaceAll(n["crime"], "_", " ")
	months := intNode(n, "prison_months")

	s := convicted
	if crime != "" {
		s += " was convicted of " + crime
	} else {
		s += " was convicted"
	}
	if enid >= 0 {
		s += " by " + c.entity(enid)
	}
	if months > 0 {
		s += " and imprisoned for a term of " + monthsToStr(months)
	}
	return s
}

func monthsToStr(months int) string {
	years := months / 12
	rem := months % 12
	if years > 0 && rem == 0 {
		return fmt.Sprintf("%d %s", years, pluralWord(years, "year", "years"))
	}
	if years > 0 {
		return fmt.Sprintf("%d %s and %d %s", years, pluralWord(years, "year", "years"),
			rem, pluralWord(rem, "month", "months"))
	}
	return fmt.Sprintf("%d %s", months, pluralWord(months, "month", "months"))
}

func pluralWord(n int, singular, pluralForm string) string {
	if n == 1 {
		return singular
	}
	return pluralForm
}

func renderAddHfSiteLink(n map[string]string, c *Context) string {
	hf := c.hf(intNode(n, "histfig"))
	siteId := intNode(n, "site")
	linkType := n["link_type"]
	structId := intNode(n, "structure")
	civId := intNode(n, "civ")

	switch linkType {
	case "seat_of_power":
		if structId >= 0 {
			if structs, ok := c.Idx.SiteStructure[siteId]; ok {
				if ss, ok := structs[structId]; ok {
					structDisplay := strings.Title(ss.Name)
					if civId >= 0 {
						structDisplay += " of " + c.entity(civId)
					}
					return hf + " ruled from " + structDisplay + c.site(siteId, " in")
				}
			}
		}
		return hf + " ruled from" + c.site(siteId, " ")
	case "home_site_retiree":
		return hf + " retired to" + c.site(siteId, " ")
	case "home_site_saved":
		return hf + " took refuge at" + c.site(siteId, " ")
	}
	return hf + " established a link to" + c.site(siteId, " ")
}

func renderRemoveHfHfLink(n map[string]string, c *Context) string {
	h := c.hf(intNode(n, "hfid"))
	t := c.hf(intNode(n, "hfid_target"))
	return h + " severed their relationship with " + t
}

// repToRelationship maps hf_rep_2_of_1 (target's view of corruptor) to a relationship noun.
func repToRelationship(rep string) string {
	switch rep {
	case "friendly":
		return "friendship"
	case "lover":
		return "romantic relationship"
	case "ally":
		return "alliance"
	case "business associate":
		return "business relationship"
	default:
		if rep != "" {
			return rep
		}
		return "relationship"
	}
}

// repToPurpose maps hf_rep_1_of_2 (corruptor's view of target) to an intent phrase.
func repToPurpose(rep string) string {
	switch rep {
	case "information source":
		return "extract information"
	case "contact":
		return "use as a contact"
	case "asset":
		return "use as an asset"
	default:
		if rep != "" {
			return rep
		}
		return ""
	}
}

func renderHfsFormedReputationRelationship(n map[string]string, c *Context) string {
	hfid1 := intNode(n, "hfid1")
	hfid2 := intNode(n, "hfid2")
	identId1 := intNode(n, "identity_id1")
	rep12 := strings.ReplaceAll(n["hf_rep_1_of_2"], "_", " ")
	rep21 := strings.ReplaceAll(n["hf_rep_2_of_1"], "_", " ")
	siteId := intNode(n, "site_id")

	// When hf1 operated under a false identity, render the intrigue form.
	if identId1 >= 0 {
		h1 := c.hf(hfid1)
		h2 := c.hf(hfid2)
		identDesc := c.identityDesc(identId1)
		rel := repToRelationship(rep21)
		purpose := repToPurpose(rep12)

		// Add race prefix for the target HF.
		targetDesc := h2
		if s, ok := c.Idx.Hf[hfid2]; ok && s.Sub != "" {
			targetDesc = "the " + strings.ToLower(s.Sub) + " " + h2
		}

		result := h1 + `, as "` + identDesc + `", formed a false ` + rel + " with " + targetDesc
		if purpose != "" {
			result += " in order to " + purpose
		}
		return result + c.site(siteId, " in")
	}

	// Fallback: symmetric reputation with no false identity.
	h1 := c.hf(hfid1)
	h2 := c.hf(hfid2)
	s := h1 + " and " + h2 + " formed a reputation"
	if rep12 != "" || rep21 != "" {
		s += " ("
		if rep12 != "" {
			s += h1 + " saw " + h2 + " as " + articled(rep12)
		}
		if rep12 != "" && rep21 != "" {
			s += "; "
		}
		if rep21 != "" {
			s += h2 + " saw " + h1 + " as " + articled(rep21)
		}
		s += ")"
	}
	return s + c.site(siteId, " in")
}

func renderFieldBattle(n map[string]string, c *Context) string {
	attGen := intNode(n, "attacker_general_hfid")
	defGen := intNode(n, "defender_general_hfid")
	attCiv := intNode(n, "attacker_civ_id")
	defCiv := intNode(n, "defender_civ_id")
	region := intNode(n, "subregion_id")

	var attacker, defender string
	if attGen >= 0 {
		attacker = c.hf(attGen) + " of " + c.entity(attCiv)
	} else {
		attacker = c.entity(attCiv)
	}
	if defGen >= 0 {
		defender = c.hf(defGen) + " of " + c.entity(defCiv)
	} else {
		defender = c.entity(defCiv)
	}
	s := attacker + " fought " + defender
	if region >= 0 {
		s += " in " + c.region(region)
	}
	return s
}

func renderEntityAllianceFormed(n map[string]string, c *Context) string {
	initiator := c.entity(intNode(n, "initiating_enid"))
	var joiners []string
	for _, idStr := range strings.Split(n["joining_enid"], ",") {
		idStr = strings.TrimSpace(idStr)
		if id, err := strconv.Atoi(idStr); err == nil && id >= 0 {
			joiners = append(joiners, c.entity(id))
		}
	}
	return initiator + " formed an alliance with " + andList(joiners)
}

func renderReclaimSite(n map[string]string, c *Context) string {
	return c.siteCiv(intNode(n, "site_civ_id"), intNode(n, "civ_id")) +
		" reclaimed " + c.site(intNode(n, "site_id"), "")
}

func renderArtifactClaimFormed(n map[string]string, c *Context) string {
	art := c.artifact(intNode(n, "artifact_id"))
	claim := strings.ReplaceAll(n["claim"], "_", " ")
	hfid := intNode(n, "hist_figure_id")
	enid := intNode(n, "entity_id")

	var claimant string
	if hfid >= 0 {
		claimant = c.hf(hfid)
	} else if enid >= 0 {
		claimant = c.entity(enid)
	} else {
		claimant = "someone"
	}
	suffix := ""
	if claim != "" {
		suffix = " as " + articled(claim)
	}
	return claimant + " claimed " + art + suffix
}

func renderCreatedWorldConstruction(n map[string]string, c *Context) string {
	civ := c.siteCiv(intNode(n, "site_civ_id"), intNode(n, "civ_id"))
	site1 := c.site(intNode(n, "site_id1"), "")
	site2 := c.site(intNode(n, "site_id2"), "")
	verb := "built"
	if intNode(n, "master_wcid") >= 0 {
		verb = "extended"
	}
	return civ + " " + verb + " a road between " + site1 + " and " + site2
}

func renderEntityPersecuted(n map[string]string, c *Context) string {
	persecutor := c.hf(intNode(n, "persecutor_hfid"))
	persecutorCiv := c.entity(intNode(n, "persecutor_enid"))
	target := c.entity(intNode(n, "target_enid"))
	siteId := intNode(n, "site_id")

	s := persecutor + " of " + persecutorCiv + " persecuted " + target + c.site(siteId, " in")

	var expelled []string
	for _, idStr := range strings.Split(n["expelled_hfid"], ",") {
		idStr = strings.TrimSpace(idStr)
		if id, err := strconv.Atoi(idStr); err == nil && id >= 0 {
			expelled = append(expelled, c.hf(id))
		}
	}
	if len(expelled) > 0 {
		s += ", expelling " + andList(expelled)
	}
	if prop := intNode(n, "property_confiscated_from_hfid"); prop >= 0 {
		s += ", confiscating property from " + c.hf(prop)
	}
	if shrines := intNode(n, "shrine_amount_destroyed"); shrines > 0 {
		s += fmt.Sprintf(", destroying %d %s", shrines, pluralWord(shrines, "shrine", "shrines"))
	}
	return s
}

func renderEntityRelocate(n map[string]string, c *Context) string {
	ent := c.entity(intNode(n, "entity_id"))
	siteId := intNode(n, "site_id")
	structId := intNode(n, "structure_id")
	s := ent + " relocated" + c.site(siteId, " to")
	if structId >= 0 {
		if structs, ok := c.Idx.SiteStructure[siteId]; ok {
			if ss, ok := structs[structId]; ok {
				s += " (" + strings.Title(ss.Name) + ")"
			}
		}
	}
	return s
}

func renderEntityPrimaryCriminals(n map[string]string, c *Context) string {
	return c.entity(intNode(n, "entity_id")) +
		" established a criminal network" + c.site(intNode(n, "site_id"), " in")
}

func renderFailedIntrigueCorruption(n map[string]string, c *Context) string {
	corruptor := c.hf(intNode(n, "corruptor_hfid"))
	target := c.hf(intNode(n, "target_hfid"))
	method := strings.ReplaceAll(n["method"], "_", " ")
	siteId := intNode(n, "site_id")
	s := corruptor + " failed to corrupt " + target
	if method != "" {
		s += " via " + method
	}
	return s + c.site(siteId, " in")
}

func renderBuildingProfileAcquired(n map[string]string, c *Context) string {
	acquirer := c.hf(intNode(n, "acquirer_hfid"))
	siteId := intNode(n, "site_id")
	lastOwner := intNode(n, "last_owner_hfid")
	s := acquirer + " acquired a building" + c.site(siteId, " in")
	if lastOwner >= 0 {
		s += " from " + c.hf(lastOwner)
	}
	return s
}

func renderHfsFormedIntrigueRelationship(n map[string]string, c *Context) string {
	corruptor := c.hf(intNode(n, "corruptor_hfid"))
	target := c.hf(intNode(n, "target_hfid"))
	method := strings.ReplaceAll(n["method"], "_", " ")
	lure := intNode(n, "lure_hfid")
	siteId := intNode(n, "site_id")
	s := corruptor + " corrupted " + target
	if method != "" {
		s += " via " + method
	}
	if lure >= 0 {
		s += " using " + c.hf(lure) + " as leverage"
	}
	return s + c.site(siteId, " in")
}

func renderNewSiteLeader(n map[string]string, c *Context) string {
	leader := c.hf(intNode(n, "new_leader_hfid"))
	civ := c.entity(intNode(n, "new_site_civ_id"))
	siteId := intNode(n, "site_id")
	return leader + " of " + civ + " became the new leader of " + c.site(siteId, "")
}

func renderRazedStructure(n map[string]string, c *Context) string {
	civ := c.entity(intNode(n, "civ_id"))
	siteId := intNode(n, "site_id")
	structId := intNode(n, "structure_id")
	if structId >= 0 {
		if structs, ok := c.Idx.SiteStructure[siteId]; ok {
			if ss, ok := structs[structId]; ok {
				return civ + " razed " + strings.Title(ss.Name) + c.site(siteId, " in")
			}
		}
	}
	return civ + " razed a structure" + c.site(siteId, " in")
}

func renderReplacedStructure(n map[string]string, c *Context) string {
	civ := c.entity(intNode(n, "civ_id"))
	siteId := intNode(n, "site_id")
	newId := intNode(n, "new_structure")
	oldId := intNode(n, "old_structure")

	newName := ""
	oldName := ""
	if structs, ok := c.Idx.SiteStructure[siteId]; ok {
		if ss, ok := structs[newId]; ok {
			newName = strings.Title(ss.Name)
		}
		if oldId >= 0 {
			if ss, ok := structs[oldId]; ok {
				oldName = strings.Title(ss.Name)
			}
		}
	}

	site := c.site(siteId, " in")
	if newName != "" && oldName != "" {
		return civ + " replaced " + oldName + " with " + newName + site
	} else if newName != "" {
		return civ + " replaced a structure with " + newName + site
	}
	return civ + " replaced a structure" + site
}

func renderTrade(n map[string]string, c *Context) string {
	trader := c.hf(intNode(n, "trader_hfid"))
	src := c.site(intNode(n, "source_site_id"), "")
	dest := c.site(intNode(n, "dest_site_id"), "")
	return trader + " traded from " + src + " to " + dest
}
