package apiv1

import (
	"context"
	"log/slog"
	"strings"

	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/galgame/kernel"
	"kun-galgame-api/internal/platform/galgame/workrepr"
	"kun-galgame-api/internal/platform/trust/gate"
	"kun-galgame-api/pkg/problem"
)

func permissionRequired() *problem.Problem {
	return problem.New(problem.CodePermissionRequired, "The caller cannot perform this operation.")
}

func optionalNote(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func trimmedNote(note *string) string {
	if note == nil {
		return ""
	}
	return strings.TrimSpace(*note)
}

func noteRequired() *problem.Problem {
	return kernel.ValidationFailed(problem.AtPointer("/note", problem.ReasonRequired, "declining needs a note that is not blank", nil))
}

// ifMatchOrAny forwards a validator, or * when there is none: catalog answers
// 428 to a write without If-Match.
func ifMatchOrAny(v string) string {
	if v == "" {
		return "*"
	}
	return v
}

func invalidTransition(object, current string, allowed []string) *problem.Problem {
	targets := "none"
	if len(allowed) > 0 {
		targets = strings.Join(allowed, ", ")
	}
	return problem.New(problem.CodeInvalidStateTransition,
		"The "+object+" is in state "+current+"; allowed targets are "+targets+".")
}

func emptyWorkSummary(workID int, displayName string) workrepr.WorkSummary {
	return workrepr.WorkSummary{
		WorkRef:           repr.NewWorkRef(workID, repr.NewCatalogName(displayName, "", nil), nil, false),
		ResourcePlatforms: []workrepr.ResourcePlatform{},
		ResourceLanguages: []workrepr.ResourceLanguage{},
	}
}

func (s *Service) checkContributionText(ctx context.Context, text string, authorID int) (gate.Verdict, *problem.Problem) {
	if strings.TrimSpace(text) == "" || s.check == nil {
		return gate.Allowed, nil
	}
	id := int64(authorID)
	verdict := s.check.Verdict(ctx, text, &id)
	switch verdict.Decision {
	case gate.DecisionDeny:
		return verdict, problem.New(problem.CodeContentRejected, "The trust-and-safety check refused the submitted text. Nothing was written.")
	case gate.DecisionHold:
		slog.Info("trust check hold", "subject_kind", gate.SubjectKindGalgame, "author_id", authorID, "matched", verdict.Matched)
	}
	return verdict, nil
}
