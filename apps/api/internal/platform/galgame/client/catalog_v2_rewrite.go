package client

import (
	"bytes"
	"encoding/json"
	"strconv"
)

func rewriteV2JSON(raw []byte, cdnBase string) []byte {
	if len(bytes.TrimSpace(raw)) == 0 {
		return raw
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var tree any
	if err := dec.Decode(&tree); err != nil {
		return raw
	}
	if !walkV2(tree, cdnBase) {
		if _, ok := tree.(map[string]any); !ok && tree == nil {
			return raw
		}
		out, err := json.Marshal(tree)
		if err != nil {
			return raw
		}
		return out
	}
	out, err := json.Marshal(tree)
	if err != nil {
		return raw
	}
	return out
}

func walkV2(node any, cdnBase string) bool {
	changed := false
	switch v := node.(type) {
	case map[string]any:
		changed = rewriteV2Object(v, cdnBase) || changed
		for k, child := range v {
			if k == "cover_slots" {
				continue
			}
			if walkV2(child, cdnBase) {
				changed = true
			}
		}
	case []any:
		for _, child := range v {
			if walkV2(child, cdnBase) {
				changed = true
			}
		}
	}
	return changed
}

func rewriteV2Object(v map[string]any, cdnBase string) bool {
	changed := false
	for _, key := range []string{"id", "work_id", "canonical_id", "character_id", "person_id", "from", "to", "from_id", "to_id"} {
		if n, ok := digitString(v[key]); ok {
			v[aliasIDKey(key)] = json.Number(n)
			if key == "from_id" {
				delete(v, "from_id")
			}
			if key == "to_id" {
				delete(v, "to_id")
			}
			changed = true
		}
	}
	if claim, ok := v["claim"].(map[string]any); ok {
		if n, ok := digitString(claim["site_work_id"]); ok {
			claim["site_work_id"] = json.Number(n)
			changed = true
		}
	}
	if companies, ok := v["companies"]; ok {
		if _, has := v["labels"]; !has {
			v["labels"] = companies
			changed = true
		}
	}
	if _, has := v["updated"]; !has {
		if u, ok := v["updated_at"]; ok {
			v["updated"] = u
			changed = true
		}
	}
	if _, has := v["created"]; !has {
		if u, ok := v["created_at"]; ok {
			v["created"] = u
			changed = true
		}
	}
	if machine, ok := v["is_machine"]; ok {
		if _, has := v["machine"]; !has {
			v["machine"] = machine
			changed = true
		}
	}
	if intro, ok := v["value"].(string); ok && v["intro"] == nil && (v["lang"] != nil || v["source"] != nil) {
		v["intro"] = intro
		changed = true
	}
	if sexual, ok := v["is_sexual"]; ok {
		if _, has := v["sexual"]; !has {
			v["sexual"] = sexual
			changed = true
		}
	}
	if lie, ok := v["is_lie"]; ok {
		if _, has := v["lie"]; !has {
			v["lie"] = lie
			changed = true
		}
	}
	if kind, ok := v["company_kind"].(string); ok {
		if _, has := v["kind"]; !has {
			v["kind"] = kind
			changed = true
		}
		if _, has := v["label_kind"]; !has {
			v["label_kind"] = kind
			changed = true
		}
	}
	// v1 sent one `kind` that meant developer/publisher; v2 split it into
	// company_kind (what the company IS) and attribution_role (what it DID on
	// this work). Only the first was ever mapped, so the detail page printed a
	// raw "game_brand" as a role chip beside the 游戏品牌 category chip.
	if role, ok := v["attribution_role"].(string); ok {
		if _, has := v["role"]; !has {
			v["role"] = role
			changed = true
		}
	}
	if kind, ok := v["tag_kind"].(string); ok {
		if _, has := v["kind"]; !has {
			v["kind"] = kind
			changed = true
		}
	}
	if kind, ok := v["title_kind"].(string); ok {
		if _, has := v["kind"]; !has {
			v["kind"] = kind
			changed = true
		}
	}
	// v2 spec gate G8 forbids a bare `kind`, so the cover's grouping travels as
	// cover_kind and the gallery renders one flat pile without this alias.
	if kind, ok := v["cover_kind"].(string); ok {
		if _, has := v["kind"]; !has {
			v["kind"] = kind
			changed = true
		}
	}
	// The rollup lane's one-hop attribution: v1 named it via_label, v2 names it
	// via_company. Absent, every rollup row reads as directly attributed, which
	// collapsed a company's own/imprint split to 52/0 where it is 39/13.
	if via, ok := v["via_company"]; ok {
		if _, has := v["via_label"]; !has {
			v["via_label"] = via
			changed = true
		}
	}
	if _, has := v["cover_slots"]; !has {
		if slots, ok := v["covers"].(map[string]any); ok {
			v["cover_slots"] = slots
			changed = true
		} else if slots := coverSlotsFromImages(v, cdnBase); slots != nil {
			v["cover_slots"] = slots
			changed = true
		}
	}
	if img, ok := v["cover"].(map[string]any); ok {
		if url := imageURL(img, cdnBase); url != "" {
			v["cover"] = url
			changed = true
		}
	}
	for _, key := range []string{"image", "figure"} {
		if img, ok := v[key].(map[string]any); ok {
			if url := imageURL(img, cdnBase); url != "" {
				v[key] = url
				if sexual, ok := img["sexual"].(string); ok {
					v[key+"_sexual"] = json.Number(strconv.Itoa(sexualLevel(sexual)))
				}
				changed = true
			}
		}
	}
	if hash, ok := v["hash"].(string); ok && hash != "" {
		if url, _ := v["url"].(string); url == "" {
			if u := bannerURLFromHash(cdnBase, hash); u != "" {
				v["url"] = u
				changed = true
			}
		}
	}
	if role, ok := v["roster_role"].(string); ok {
		if _, has := v["kind"]; !has {
			v["kind"] = role
			changed = true
		}
	}
	if spoiler, ok := v["spoiler"].(string); ok {
		v["spoiler"] = spoilerLevel(spoiler)
		changed = true
	}
	// The work's tag rows are the one place v2 names the canonical tag `id`
	// while every forum reader calls it canonical_id — and catalog_detail.go
	// drops a row whose canonical_id is 0, so the mismatch empties the tag
	// panel instead of degrading it. A tag row is the only object carrying
	// both a kind and a spoiler; the standalone tag list row has no spoiler.
	if _, hasKind := v["tag_kind"]; hasKind {
		if _, hasSpoiler := v["spoiler"]; hasSpoiler {
			if _, has := v["canonical_id"]; !has {
				if id, ok := v["id"]; ok && id != nil {
					v["canonical_id"] = id
					changed = true
				}
			}
		}
	}
	if sexual, ok := v["sexual"].(string); ok {
		v["sexual"] = json.Number(strconv.Itoa(sexualLevel(sexual)))
		changed = true
	}
	for _, pair := range [][2]string{{"logo", "logo_hash"}, {"photo", "photo_hash"}} {
		if img, ok := v[pair[0]].(map[string]any); ok {
			if hash, _ := img["hash"].(string); hash != "" {
				if _, has := v[pair[1]]; !has {
					v[pair[1]] = hash
					changed = true
				}
			}
		}
	}
	if kind, ok := v["alias_kind"].(string); ok {
		if _, has := v["kind"]; !has {
			v["kind"] = kind
			changed = true
		}
	}
	if gender, ok := v["gender"].(string); ok {
		if code, known := genderCode(gender); known {
			v["gender"] = json.Number(strconv.Itoa(code))
		} else {
			v["gender"] = nil
		}
		changed = true
	}
	for _, pair := range [][2]string{{"birth_year", "birth_y"}, {"birth_month", "birth_m"}, {"birth_day", "birth_d"}} {
		if n, ok := v[pair[0]]; ok {
			if _, has := v[pair[1]]; !has {
				v[pair[1]] = n
				changed = true
			}
		}
	}
	if name, ok := v["character_name"]; ok {
		if _, has := v["character"]; !has {
			v["character"] = name
			changed = true
		}
	}
	if obj, ok := v["object"].(string); ok && obj == "search_result" {
		if t, ok := v["target_object"].(string); ok {
			v["entity_type"] = searchEntityType(t)
			changed = true
		}
	}
	return changed
}

func aliasIDKey(key string) string {
	switch key {
	case "from_id":
		return "from"
	case "to_id":
		return "to"
	default:
		return key
	}
}

func digitString(v any) (string, bool) {
	s, ok := v.(string)
	if !ok || s == "" {
		return "", false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return "", false
		}
	}
	return s, true
}

func coverSlotsFromImages(v map[string]any, cdnBase string) map[string]any {
	if _, hasPortrait := v["portrait"]; hasPortrait {
		return nil
	}
	if !looksLikeV2Image(v["cover"]) && !looksLikeV2Image(v["banner"]) {
		return nil
	}
	portrait := imageToSlot(v["cover"], cdnBase)
	banner := imageToSlot(v["banner"], cdnBase)
	if portrait == nil && banner == nil {
		return nil
	}
	return map[string]any{"portrait": portrait, "portrait_sfw": imageToSlot(v["cover_sfw"], cdnBase), "banner": banner}
}

func looksLikeV2Image(v any) bool {
	img, ok := v.(map[string]any)
	if !ok {
		return false
	}
	if url, _ := img["url"].(string); url != "" {
		return true
	}
	hash, _ := img["hash"].(string)
	return hash != ""
}

func imageURL(img map[string]any, cdnBase string) string {
	if url, _ := img["url"].(string); url != "" {
		return url
	}
	hash, _ := img["hash"].(string)
	return bannerURLFromHash(cdnBase, hash)
}

func imageToSlot(v any, cdnBase string) map[string]any {
	img, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	url := imageURL(img, cdnBase)
	if url == "" {
		return nil
	}
	slot := map[string]any{"url": url, "source": img["source"]}
	if w, ok := img["width"]; ok {
		slot["width"] = w
	}
	if h, ok := img["height"]; ok {
		slot["height"] = h
	}
	if th, ok := img["thumbhash"]; ok {
		slot["thumbhash"] = th
	}
	if sexual, ok := img["sexual"].(string); ok {
		slot["sexual"] = json.Number(strconv.Itoa(sexualLevel(sexual)))
	}
	return slot
}

func spoilerLevel(s string) int {
	switch s {
	case "minimum", "minor":
		return 1
	case "spoilered", "major":
		return 2
	default:
		return 0
	}
}

// sexualLevel maps the image grading enum back onto v1's integer scale, which
// is what the cover gate compares against. Decoding it as a string is not an
// option: the cover block is typed int, so one "safe" made the WHOLE work
// detail fail to decode rather than just that field.
func sexualLevel(s string) int {
	switch s {
	case "suggestive":
		return 1
	case "explicit":
		return 2
	default:
		return 0
	}
}

func genderCode(s string) (int, bool) {
	switch s {
	case "male":
		return 1, true
	case "female":
		return 2, true
	default:
		return 0, false
	}
}

func searchEntityType(object string) string {
	switch object {
	case "company":
		return "label"
	case "credit_name":
		return "name"
	default:
		return object
	}
}
