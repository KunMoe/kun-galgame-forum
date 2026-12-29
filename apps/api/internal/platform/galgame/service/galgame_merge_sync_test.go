package service

import (
	"context"
	stderrors "errors"
	"testing"

	"kun-galgame-api/internal/platform/galgame/client"
	mergeRepo "kun-galgame-api/internal/platform/galgame/merge/repository"
	"kun-galgame-api/pkg/errors"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

type fakeMergeRepo struct {
	local     map[int]bool
	folds     [][2]int
	err       error
	active    map[int]int
	unfolds   []int
	unfoldErr error
}

func newFakeMerge(ids ...int) *fakeMergeRepo {
	local := make(map[int]bool, len(ids))
	for _, id := range ids {
		local[id] = true
	}
	return &fakeMergeRepo{local: local}
}

func (f *fakeMergeRepo) ReferencedIDsIn(_ context.Context, ids []int) ([]int, error) {
	if f.err != nil {
		return nil, f.err
	}
	var out []int
	for _, id := range ids {
		if f.local[id] {
			out = append(out, id)
		}
	}
	return out, nil
}

func (f *fakeMergeRepo) Fold(_ context.Context, oldWorkID, newWorkID int) (mergeRepo.MergeCounts, error) {
	f.folds = append(f.folds, [2]int{oldWorkID, newWorkID})
	delete(f.local, oldWorkID)
	if f.active == nil {
		f.active = map[int]int{}
	}
	f.active[oldWorkID] = newWorkID
	return mergeRepo.MergeCounts{}, nil
}

func (f *fakeMergeRepo) ActiveFold(_ context.Context, oldWorkID int) (*mergeRepo.MergeFold, error) {
	if to, ok := f.active[oldWorkID]; ok {
		return &mergeRepo.MergeFold{OldWorkID: oldWorkID, NewWorkID: to}, nil
	}
	return nil, nil
}

func (f *fakeMergeRepo) FoldChain(_ context.Context, workID int) ([]int, error) {
	chain := []int{workID}
	for to, ok := f.active[workID]; ok; to, ok = f.active[to] {
		chain = append(chain, to)
	}
	return chain, nil
}

func (f *fakeMergeRepo) Unfold(_ context.Context, oldWorkID int) (*mergeRepo.UnfoldReport, error) {
	if f.unfoldErr != nil {
		return nil, f.unfoldErr
	}
	to, ok := f.active[oldWorkID]
	if !ok {
		return nil, nil
	}
	f.unfolds = append(f.unfolds, oldWorkID)
	delete(f.active, oldWorkID)
	f.local[oldWorkID] = true
	return &mergeRepo.UnfoldReport{OldWorkID: oldWorkID, NewWorkID: to}, nil
}

type fakeSurvivors struct {
	rendered map[int]bool
	movedTo  map[int]int64
	alive    map[int]bool
	down     bool
}

func (f fakeSurvivors) WorkFate(_ context.Context, workID int64) (client.Absence, bool, *errors.AppError) {
	if f.down {
		return client.Absence{}, false, errors.ErrInternal("catalog down")
	}
	return client.Absence{MovedTo: f.movedTo[int(workID)]}, f.alive[int(workID)], nil
}

func (f fakeSurvivors) MirrorByCatalogIDs(_ context.Context, ids []int64) (rendered, hidden map[int]client.CatalogMirror, appErr *errors.AppError) {
	if f.down {
		return nil, nil, errors.ErrInternal("catalog down")
	}
	rendered, hidden = map[int]client.CatalogMirror{}, map[int]client.CatalogMirror{}
	for _, id := range ids {
		if f.rendered[int(id)] {
			rendered[int(id)] = client.CatalogMirror{}
		} else {
			hidden[int(id)] = client.CatalogMirror{}
		}
	}
	return rendered, hidden, nil
}

func TestFold_LocalRetiredIDMovesOntoSurvivor(t *testing.T) {
	repo := newFakeMerge(5904, 61101)
	s := &GalgameMergeSync{mergeRepo: repo, survivors: fakeSurvivors{rendered: map[int]bool{61101: true}}}

	folded, deferred := s.fold(t.Context(), map[int]int64{5904: 61101})
	if folded != 1 || deferred != 0 {
		t.Errorf("folded=%d deferred=%d, want 1/0", folded, deferred)
	}
	if len(repo.folds) != 1 || repo.folds[0] != [2]int{5904, 61101} {
		t.Errorf("folds = %v, want [5904 61101]", repo.folds)
	}
}

func TestFold_UnreferencedIDIsANoOp(t *testing.T) {
	repo := newFakeMerge(61101)
	s := &GalgameMergeSync{mergeRepo: repo}

	folded, deferred := s.fold(t.Context(), map[int]int64{5904: 61101})
	if folded != 0 || deferred != 0 {
		t.Errorf("folded=%d deferred=%d, want 0/0", folded, deferred)
	}
	if len(repo.folds) != 0 {
		t.Errorf("folds = %v, want none", repo.folds)
	}
}

func TestFold_IdentityRedirectIsSkipped(t *testing.T) {
	repo := newFakeMerge(61101)
	s := &GalgameMergeSync{mergeRepo: repo}

	folded, deferred := s.fold(t.Context(), map[int]int64{61101: 61101})
	if folded != 0 || deferred != 0 {
		t.Errorf("folded=%d deferred=%d, want 0/0", folded, deferred)
	}
	if len(repo.folds) != 0 {
		t.Errorf("folds = %v, want none", repo.folds)
	}
}

func TestFold_HiddenSurvivorIsParked(t *testing.T) {
	repo := newFakeMerge(206987)
	s := &GalgameMergeSync{mergeRepo: repo, survivors: fakeSurvivors{}}

	folded, deferred := s.fold(t.Context(), map[int]int64{206987: 226964})
	if folded != 0 || deferred != 1 {
		t.Errorf("folded=%d deferred=%d, want 0/1", folded, deferred)
	}
	if len(repo.folds) != 0 {
		t.Errorf("folds = %v, want none: the survivor is a page nobody can open", repo.folds)
	}
}

func TestFold_SurvivorLookupFailureParks(t *testing.T) {
	repo := newFakeMerge(5904)
	s := &GalgameMergeSync{mergeRepo: repo, survivors: fakeSurvivors{down: true}}

	folded, deferred := s.fold(t.Context(), map[int]int64{5904: 61101})
	if folded != 0 || deferred != 1 {
		t.Errorf("folded=%d deferred=%d, want 0/1", folded, deferred)
	}
	if len(repo.folds) != 0 {
		t.Errorf("folds = %v, want none until the survivor can be looked up", repo.folds)
	}
}

func TestFold_ReferenceLookupFailureParksTheBatch(t *testing.T) {
	repo := newFakeMerge(5904)
	repo.err = stderrors.New("relation does not exist")
	s := &GalgameMergeSync{mergeRepo: repo, survivors: fakeSurvivors{rendered: map[int]bool{61101: true}}}

	folded, deferred := s.fold(t.Context(), map[int]int64{5904: 61101, 7001: 61101})
	if folded != 0 || deferred != 2 {
		t.Errorf("folded=%d deferred=%d, want 0/2: the cursor moves on, so only the deferred hash still names them", folded, deferred)
	}
	if len(repo.folds) != 0 {
		t.Errorf("folds = %v, want none", repo.folds)
	}
}

func TestRetry_FollowsARedirectCatalogRepointed(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr(), MaxRetries: 0})
	mr.HSet(mergeDeferredKey, "212729", "214652", "206987", "226964")

	repo := newFakeMerge(212729, 206987)
	s := &GalgameMergeSync{mergeRepo: repo, rdb: rdb, survivors: fakeSurvivors{
		rendered: map[int]bool{240001: true},
		movedTo:  map[int]int64{212729: 240001},
	}}

	folded, deferred := s.retryDeferred(t.Context())
	if folded != 1 || deferred != 1 {
		t.Errorf("folded=%d deferred=%d, want 1/1", folded, deferred)
	}
	if len(repo.folds) != 1 || repo.folds[0] != [2]int{212729, 240001} {
		t.Errorf("folds = %v, want [212729 240001]: the unmerge repointed the redirect after it was parked", repo.folds)
	}
	if got, _ := mr.HKeys(mergeDeferredKey); len(got) != 1 || got[0] != "206987" {
		t.Errorf("still parked = %v, want only 206987, whose survivor is still hidden", got)
	}
	if got := mr.HGet(mergeDeferredKey, "206987"); got != "226964" {
		t.Errorf("206987 parked on %q, want 226964 when catalog names no other survivor", got)
	}
}

func TestRetry_DropsAFoldWhoseMergeWasUndone(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr(), MaxRetries: 0})
	mr.HSet(mergeDeferredKey, "5904", "61101")

	repo := newFakeMerge(5904)
	s := &GalgameMergeSync{mergeRepo: repo, rdb: rdb, survivors: fakeSurvivors{
		rendered: map[int]bool{61101: true},
		alive:    map[int]bool{5904: true},
	}}

	folded, deferred := s.retryDeferred(t.Context())
	if folded != 0 || deferred != 0 || len(repo.folds) != 0 {
		t.Errorf("folded=%d deferred=%d folds=%v: an undone merge must not fold the revived work", folded, deferred, repo.folds)
	}
	if mr.Exists(mergeDeferredKey) {
		t.Errorf("still parked: %v", mr.HGet(mergeDeferredKey, "5904"))
	}
}

func TestApplyPage_RevokedRedirectUnparksAndNeverFolds(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr(), MaxRetries: 0})
	mr.HSet(mergeDeferredKey, "5904", "61101")

	repo := newFakeMerge(5904, 7001)
	s := &GalgameMergeSync{mergeRepo: repo, rdb: rdb, survivors: fakeSurvivors{rendered: map[int]bool{61101: true, 7002: true}}}

	folded, _, _ := s.applyPage(t.Context(), []client.CatalogRedirect{
		{OldID: 5904, CurrentID: 61101, Revoked: true},
		{OldID: 7001, CurrentID: 7002},
	})
	if folded != 1 || len(repo.folds) != 1 || repo.folds[0] != [2]int{7001, 7002} {
		t.Errorf("folded=%d folds=%v, want only 7001 → 7002", folded, repo.folds)
	}
	if mr.Exists(mergeDeferredKey) {
		t.Errorf("a revoked merge stayed parked on %q", mr.HGet(mergeDeferredKey, "5904"))
	}
}

func TestApplyPage_RevokedRedirectUnfoldsAFoldThatRan(t *testing.T) {
	repo := newFakeMerge()
	repo.active = map[int]int{5904: 61101}
	s := &GalgameMergeSync{mergeRepo: repo, survivors: fakeSurvivors{rendered: map[int]bool{61101: true}}}

	if _, _, err := s.applyPage(t.Context(), []client.CatalogRedirect{{OldID: 5904, CurrentID: 5904, Revoked: true}}); err != nil {
		t.Fatal(err)
	}
	if len(repo.unfolds) != 1 || repo.unfolds[0] != 5904 || len(repo.folds) != 0 {
		t.Errorf("unfolds=%v folds=%v, want 5904 folded back and nothing folded", repo.unfolds, repo.folds)
	}
}

func TestApplyPage_RepointedRedirectMovesTheRowsToTheNewSurvivor(t *testing.T) {
	repo := newFakeMerge()
	repo.active = map[int]int{5904: 61101}
	s := &GalgameMergeSync{mergeRepo: repo, survivors: fakeSurvivors{rendered: map[int]bool{61101: true, 70000: true}}}

	if _, _, err := s.applyPage(t.Context(), []client.CatalogRedirect{{OldID: 5904, CurrentID: 70000}}); err != nil {
		t.Fatal(err)
	}
	if len(repo.unfolds) != 1 || len(repo.folds) != 1 || repo.folds[0] != [2]int{5904, 70000} {
		t.Errorf("unfolds=%v folds=%v, want 5904 folded back off 61101 and onto 70000", repo.unfolds, repo.folds)
	}
}

func TestApplyPage_FlattenedRedirectLeavesTheRowsWhereTheChainTookThem(t *testing.T) {
	repo := newFakeMerge()
	repo.active = map[int]int{5904: 61101, 61101: 70000}
	s := &GalgameMergeSync{mergeRepo: repo, survivors: fakeSurvivors{rendered: map[int]bool{70000: true}}}

	if _, _, err := s.applyPage(t.Context(), []client.CatalogRedirect{{OldID: 5904, CurrentID: 70000}}); err != nil {
		t.Fatal(err)
	}
	if len(repo.unfolds) != 0 || len(repo.folds) != 0 {
		t.Errorf("unfolds=%v folds=%v, want nothing: 61101 already carried them to 70000", repo.unfolds, repo.folds)
	}
}

func TestApplyPage_AFailedUnfoldHoldsThePage(t *testing.T) {
	repo := newFakeMerge()
	repo.active = map[int]int{5904: 61101}
	repo.unfoldErr = stderrors.New("db down")
	s := &GalgameMergeSync{mergeRepo: repo}

	if _, _, err := s.applyPage(t.Context(), []client.CatalogRedirect{{OldID: 5904, CurrentID: 5904, Revoked: true}}); err == nil {
		t.Error("a failed unfold must stop the cursor so the revoke is read again")
	}
}
