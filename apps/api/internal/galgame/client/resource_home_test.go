package client

import (
	"encoding/json"
	"strings"
	"testing"
)

func v2Row(t *testing.T, raw string) CatalogWorkListItem {
	t.Helper()
	var row CatalogWorkListItem
	if err := json.Unmarshal(rewriteV2JSON([]byte(raw), ""), &row); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return row
}

const (
	rpgTag   = `{"id":"732","display_name":"RPG","source":"bangumi","tier":"core","tag_kind":"meta","spoiler":"none","is_sexual":false,"work_count":4388}`
	plainTag = `{"id":"33","display_name":"养成","source":"bangumi","tier":"core","tag_kind":"content","spoiler":"none","is_sexual":false,"work_count":900}`
	// An unmapped row has no canonical id, whatever its name says.
	unmappedRPG = `{"id":null,"display_name":"ERO-RPG","source":"bangumi","tier":null,"tag_kind":null,"spoiler":"none","is_sexual":false,"work_count":null}`
)

func TestHostsResources(t *testing.T) {
	for name, tc := range map[string]struct {
		row  string
		want bool
	}{
		"japanese galgame": {
			`{"id":"1","olang":"ja","refs":[{"source":"vndb","external_id":"v17"}],"tags":[` + plainTag + `]}`, true},
		"doujin rpg without vndb": {
			`{"id":"2","olang":"ja","refs":[{"source":"bangumi","external_id":"555517"}],"tags":[` + plainTag + `,` + rpgTag + `]}`, false},
		"rpg tag on a visual novel vndb lists": {
			`{"id":"3","olang":"ja","refs":[{"source":"vndb","external_id":"v2"}],"tags":[` + rpgTag + `]}`, true},
		"vndb release ref only": {
			`{"id":"4","olang":"ja","refs":[{"source":"vndb","external_id":"r69531"}],"tags":[` + rpgTag + `]}`, true},
		"no vndb and no genre tag": {
			`{"id":"5","olang":"ja","refs":[],"tags":[` + plainTag + `]}`, true},
		"genre tag marked as a spoiler": {
			`{"id":"9","olang":"ja","refs":[],"tags":[` + strings.Replace(rpgTag, `"spoiler":"none"`, `"spoiler":"minor"`, 1) + `]}`, true},
		"genre named only by an unmapped tag": {
			`{"id":"6","olang":"ja","refs":[],"tags":[` + unmappedRPG + `]}`, true},
		"english original": {
			`{"id":"7","olang":"en","refs":[{"source":"vndb","external_id":"v9"}],"tags":[]}`, false},
		"chinese doujin rpg": {
			`{"id":"8","olang":"zh-Hans","refs":[],"tags":[` + rpgTag + `]}`, false},
	} {
		t.Run(name, func(t *testing.T) {
			row := v2Row(t, tc.row)
			if got := row.HostsResources(); got != tc.want {
				t.Errorf("HostsResources() = %v, want %v (tags %+v)", got, tc.want, row.Tags)
			}
		})
	}
}

func TestHostsResourcesAgreesOnTheDetail(t *testing.T) {
	var d CatalogWorkDetail
	raw := `{"id":"2","olang":"ja","refs":[{"source":"dlsite","external_id":"RJ01"}],"tags":[` + rpgTag + `]}`
	if err := json.Unmarshal(rewriteV2JSON([]byte(raw), ""), &d); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if d.HostsResources() {
		t.Error("the detail of a doujin RPG says the forum hosts its resources")
	}
}
