package apiv1

import (
	"errors"
	"strconv"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/pkg/problem"
)

var errUnconfigured = errors.New("apiv1 messages: service is not configured")

func parseUpToID(id repr.DecimalID) (int, *problem.Problem) {
	n, err := strconv.Atoi(string(id))
	if err != nil || n < 0 {
		return 0, httpapi.NotFound()
	}
	return n, nil
}

func permissionRequired() *problem.Problem {
	return problem.New(problem.CodePermissionRequired, "The caller may only recall their own messages.")
}

func (s *Service) ready() *problem.Problem {
	if s == nil || s.messages == nil || s.messages.DB() == nil || s.chats == nil || s.chats.DB() == nil || s.users == nil || s.convert == nil {
		return problem.Internal(errUnconfigured)
	}
	return nil
}
