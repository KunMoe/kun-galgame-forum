package repository

import (
	"errors"
	"testing"

	"kun-galgame-api/internal/platform/galgame/model"
)

func TestListTotalsCountOncePerFilter(t *testing.T) {
	var totals listTotals
	counted := 0
	count := func() (int64, error) { counted++; return int64(counted), nil }
	ask := func(f model.GalgameListFilter) int64 {
		t.Helper()
		n, err := totals.get(f, count)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}

	base := model.GalgameListFilter{JaZhOriginalOnly: true, Page: 1, Limit: 24, SortField: "view"}
	other := base
	other.Page, other.SortField = 9, "created"
	if ask(base) != 1 || ask(other) != 1 {
		t.Error("another page or order of the same list was counted again")
	}
	safe := base
	safe.SFWOnly = true
	if ask(safe) != 2 {
		t.Error("an SFW reader was given the total of the full list")
	}
	personal := base
	personal.ExcludeIDs = []int{1}
	if first := ask(personal); ask(personal) == first {
		t.Error("a list that names its works was kept")
	}

	if _, err := totals.get(model.GalgameListFilter{Type: "x"}, func() (int64, error) { return 0, errors.New("down") }); err == nil {
		t.Error("a failed count was swallowed")
	}
	if ask(model.GalgameListFilter{Type: "x"}) == 0 {
		t.Error("a failed count was kept")
	}
}
