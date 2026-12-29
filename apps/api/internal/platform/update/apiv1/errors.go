package apiv1

import (
	"fmt"
	"strings"

	"kun-galgame-api/pkg/problem"
)

func permissionRequired(detail string) *problem.Problem {
	return problem.New(problem.CodePermissionRequired, detail)
}

func invalidTransition(from int, to string) *problem.Problem {
	current, _ := stateToken(from)
	allowed := allowedTargets(from)
	targets := "none; it is final"
	if len(allowed) > 0 {
		targets = strings.Join(allowed, ", ")
	}
	return problem.New(problem.CodeInvalidStateTransition,
		fmt.Sprintf("The todo is %s and cannot move to %s. From %s it can move to: %s.", current, to, current, targets))
}

func notEditable(from int) *problem.Problem {
	current, _ := stateToken(from)
	return problem.New(problem.CodeInvalidStateTransition,
		fmt.Sprintf("The todo is %s; only a pending or in_progress todo can be edited.", current))
}
