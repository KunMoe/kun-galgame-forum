package apiv1

import (
	"context"
	"errors"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/middleware"
	permissionService "kun-galgame-api/internal/platform/permission/service"
	"kun-galgame-api/pkg/perm"
	"kun-galgame-api/pkg/problem"
)

// A role gate on purpose, not a permission key: overrides must never be able
// to lock admins out of the surface that repairs overrides.
func requireAdmin(ctx context.Context) (*middleware.UserInfo, *problem.Problem) {
	u := httpapi.User(ctx)
	if u == nil || !u.CanAdminister() {
		return nil, httpapi.PermissionRequired()
	}
	return u, nil
}

func operator(u *middleware.UserInfo) permissionService.Operator {
	return permissionService.Operator{ID: u.ID, Rank: perm.Rank(u.Roles), Holds: u.Can}
}

func mapErr(err error) *problem.Problem {
	var ve *permissionService.ValidationError
	switch {
	case errors.As(err, &ve):
		fields := make([]problem.FieldError, len(ve.Violations))
		for i, v := range ve.Violations {
			if v.Parameter != "" {
				fields[i] = problem.AtParameter(v.Parameter, v.Reason, v.Detail, nil)
			} else {
				fields[i] = problem.AtPointer(v.Pointer, v.Reason, v.Detail, nil)
			}
		}
		return problem.New(problem.CodeValidationFailed, "The request is syntactically valid but semantically not.", fields...)
	case errors.Is(err, permissionService.ErrUserNotFound):
		return httpapi.NotFound()
	case errors.Is(err, permissionService.ErrUserLookup):
		return problem.Unavailable(err)
	}
	return problem.Internal(err)
}

func toPermissions(ps []perm.Permission) []Permission {
	out := make([]Permission, len(ps))
	for i, p := range ps {
		out[i] = Permission(p)
	}
	return out
}

func toOverrides(ovs []perm.Override) []PermissionOverride {
	out := make([]PermissionOverride, len(ovs))
	for i, ov := range ovs {
		out[i] = PermissionOverride{Permission: Permission(ov.Permission), Effect: ov.Effect}
	}
	return out
}

func fromOverrides(ovs []PermissionOverride) []perm.Override {
	out := make([]perm.Override, len(ovs))
	for i, ov := range ovs {
		out[i] = perm.Override{Permission: perm.Permission(ov.Permission), Effect: ov.Effect}
	}
	return out
}

type permissionSetOutput struct {
	Body PermissionSet
}

func (s *Service) getMyPermissions(ctx context.Context, _ *struct{}) (*permissionSetOutput, error) {
	u := httpapi.User(ctx)
	held := make([]Permission, 0)
	for _, p := range perm.Catalog() {
		if u.Can(p) {
			held = append(held, Permission(p))
		}
	}
	return &permissionSetOutput{Body: PermissionSet{Object: "permission_set", Permissions: held}}, nil
}
