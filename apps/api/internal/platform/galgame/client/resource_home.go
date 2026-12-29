package client

// Catalog's canonical tag ids for RPG, SLG, action and 3D games. A work tag's
// display_name and source are open vocabulary that /v2 says must not be used
// as a discriminant; the canonical id is the stable name of the tag.
var doujinGameTagIDs = map[int64]bool{
	8:    true, // SLG
	682:  true, // 角色扮演游戏（RPG）
	710:  true, // 3D
	711:  true, // 3D作品
	713:  true, // ACT
	720:  true, // HRPG
	732:  true, // RPG
	733:  true, // RPGMaker
	734:  true, // RPG制作大师
	1159: true, // 战略模拟游戏（SLG）
	1160: true, // 战略角色扮演游戏（SRPG）
	5652: true, // ARPG
	5666: true, // SRPG
	5936: true, // ERO-SLG
	5963: true, // RPGBakin
}

// In 2026-12, 858 works with resources here had both an RPG or SLG tag and a
// VNDB entry: visual novels with game systems, such as Rance. A VNDB ref, of
// the work or of one of its releases, keeps a work here.
func isDoujinGame(refs []catRef, tags []catWorkTag) bool {
	for _, r := range refs {
		if r.Source == "vndb" {
			return false
		}
	}
	// The works list face, which the create gate reads, carries no spoiler
	// tags; the detail face does, and would hide the button on a work the gate
	// still takes resources for.
	for _, t := range tags {
		if t.Spoiler == 0 && doujinGameTagIDs[t.CanonicalID] {
			return true
		}
	}
	return false
}

func hostsResources(olang string, refs []catRef, tags []catWorkTag) bool {
	return IsJaZhOriginal(olang) && !isDoujinGame(refs, tags)
}

// HostsResources needs the row read with include=refs,tags.
func (it *CatalogWorkListItem) HostsResources() bool {
	return hostsResources(it.OLang, it.Refs, it.Tags)
}

func (d *CatalogWorkDetail) HostsResources() bool {
	return hostsResources(d.OLang, d.Refs, d.Tags)
}
