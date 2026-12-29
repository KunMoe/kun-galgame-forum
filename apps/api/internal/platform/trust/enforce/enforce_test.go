package enforce

import (
	"context"
	"testing"

	"kun-galgame-api/internal/infrastructure/database/testdb"
)

func TestApplyIdempotentAndRoutes(t *testing.T) {
	db := testdb.Open(t)

	const dispID int64 = 2_000_000_777
	testdb.Exec(t, db, "DELETE FROM trust_disposition_applied WHERE disposition_id = $1", dispID)
	defer testdb.Exec(t, db, "DELETE FROM trust_disposition_applied WHERE disposition_id = $1", dispID)

	var hideCalls, removeCalls int
	reg := Registry{
		"forum_reply": {
			Hide:     func(_ context.Context, _ int) error { hideCalls++; return nil },
			Remove:   func(_ context.Context, _ int) error { removeCalls++; return nil },
			AuthorID: func(_ context.Context, _ int) (int, error) { return 0, nil },
		},
	}
	svc := NewService(db, reg, nil)

	cb := TrustCallback{DispositionID: dispID, SubjectKind: "forum_reply", SubjectID: "123", Action: ActionHide}

	if err := svc.Apply(context.Background(), cb); err != nil {
		t.Fatalf("first apply: %v", err)
	}
	if hideCalls != 1 {
		t.Fatalf("expected 1 hide call, got %d", hideCalls)
	}
	var recorded bool
	testdb.Read(t, db, &recorded, "SELECT EXISTS(SELECT 1 FROM trust_disposition_applied WHERE disposition_id = $1)", dispID)
	if !recorded {
		t.Fatal("disposition not recorded")
	}

	if err := svc.Apply(context.Background(), cb); err != nil {
		t.Fatalf("replay apply: %v", err)
	}
	if hideCalls != 1 {
		t.Fatalf("replay must not re-dispatch; hide calls = %d", hideCalls)
	}

	const dispID2 int64 = 2_000_000_778
	testdb.Exec(t, db, "DELETE FROM trust_disposition_applied WHERE disposition_id = $1", dispID2)
	defer testdb.Exec(t, db, "DELETE FROM trust_disposition_applied WHERE disposition_id = $1", dispID2)
	if err := svc.Apply(context.Background(), TrustCallback{DispositionID: dispID2, SubjectKind: "user", SubjectID: "5", Action: ActionRemove}); err != nil {
		t.Fatalf("no-adapter apply: %v", err)
	}
	if removeCalls != 0 {
		t.Fatalf("user has no adapter; remove must not be called, got %d", removeCalls)
	}
}
