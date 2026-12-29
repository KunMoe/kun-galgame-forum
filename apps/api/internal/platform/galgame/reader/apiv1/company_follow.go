package apiv1

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/galgame/client"
	entityapiv1x "kun-galgame-api/internal/platform/galgame/entity/apiv1"
	"kun-galgame-api/internal/platform/galgame/kernel"
	"kun-galgame-api/pkg/catalogclient"
	legacyErrors "kun-galgame-api/pkg/errors"
	"kun-galgame-api/pkg/problem"
)

const (
	companyFollowSweepPage  = 100
	companyFollowSweepPages = 10
)

type companyTaxonomy interface {
	CatalogTaxonomyList(ctx context.Context, entity string, q url.Values) (*client.CatalogTaxonomyPage, *legacyErrors.AppError)
}

type companyFollowPathInput struct {
	CompanyID string `path:"company_id" pattern:"^[1-9][0-9]{0,18}$" maxLength:"19" doc:"Company id."`
}

type CompanyFollowState struct {
	Object      string         `json:"object" enum:"company_follow_state" maxLength:"20" doc:"Type discriminant. Always company_follow_state."`
	ID          repr.DecimalID `json:"id" doc:"Company id, the same value as company_id."`
	CompanyID   repr.DecimalID `json:"company_id" doc:"Company id: the catalog company id, which is also the id in the web's /galgame/official/{id}."`
	IsFollowing bool           `json:"is_following" doc:"Whether the caller follows this company."`
}

type companyFollowStateOutput struct {
	Body CompanyFollowState
}

type listUserFollowedCompaniesInput struct {
	UserID string `path:"user_id" pattern:"^[1-9][0-9]{0,18}$" maxLength:"19" doc:"User id."`
	Page   int    `query:"page" minimum:"1" default:"1" doc:"1-based page number. page × limit may not exceed 10000."`
	Limit  int    `query:"limit" minimum:"1" maximum:"100" default:"24" doc:"Page size. 1–100, default 24. Values above 100 are rejected, not clamped."`
}

type listMyFollowedCompaniesInput struct {
	Page  int `query:"page" minimum:"1" default:"1" doc:"1-based page number. page × limit may not exceed 10000."`
	Limit int `query:"limit" minimum:"1" maximum:"100" default:"24" doc:"Page size. 1–100, default 24. Values above 100 are rejected, not clamped."`
}

type FollowedCompany struct {
	Object     string                      `json:"object" enum:"followed_company" maxLength:"16" doc:"Type discriminant. Always followed_company."`
	Company    entityapiv1x.CompanySummary `json:"company" doc:"The followed company."`
	FollowedAt *repr.DateTime              `json:"followed_at" doc:"When the caller followed this company. null when catalog did not send a time."`
}

type FollowedCompanyList struct {
	Object        string            `json:"object" enum:"list" maxLength:"4" doc:"Type discriminant. Always list."`
	Items         []FollowedCompany `json:"items" doc:"Members of this page, newest follow first. Empty array, never null."`
	Total         int               `json:"total" minimum:"0" doc:"Follows in the swept list, minus companies on this page that catalog no longer renders."`
	TotalRelation string            `json:"total_relation" enum:"eq,gte" maxLength:"3" doc:"eq when total is exact, gte when the source could only count a lower bound and there are at least that many."`
	IsTruncated   bool              `json:"is_truncated" doc:"Whether the upstream sweep stopped at the 10×100 cap."`
}

type listMyFollowedCompaniesOutput struct {
	Body FollowedCompanyList
}

func (s *Service) getMyCompanyFollow(ctx context.Context, in *companyFollowPathInput) (*companyFollowStateOutput, error) {
	token, id, p := s.companyFollowCall(ctx, in.CompanyID)
	if p != nil {
		return nil, p
	}
	following, err := s.catalog.MyCompanyFollow(ctx, token, id)
	if err != nil {
		return nil, kernel.UpstreamProblem(err, false)
	}
	return &companyFollowStateOutput{Body: companyFollowState(id, following)}, nil
}

func (s *Service) putMyCompanyFollow(ctx context.Context, in *companyFollowPathInput) (*companyFollowStateOutput, error) {
	token, id, p := s.companyFollowCall(ctx, in.CompanyID)
	if p != nil {
		return nil, p
	}
	if err := s.catalog.FollowCompany(ctx, token, id); err != nil {
		return nil, kernel.UpstreamProblem(err, false)
	}
	return &companyFollowStateOutput{Body: companyFollowState(id, true)}, nil
}

func (s *Service) deleteMyCompanyFollow(ctx context.Context, in *companyFollowPathInput) (*companyFollowStateOutput, error) {
	token, id, p := s.companyFollowCall(ctx, in.CompanyID)
	if p != nil {
		return nil, p
	}
	if err := s.catalog.UnfollowCompany(ctx, token, id); err != nil {
		return nil, kernel.UpstreamProblem(err, false)
	}
	return &companyFollowStateOutput{Body: companyFollowState(id, false)}, nil
}

func (s *Service) companyFollowCall(ctx context.Context, raw string) (string, int64, *problem.Problem) {
	if _, p := s.RequireActive(ctx); p != nil {
		return "", 0, p
	}
	token, p := httpapi.RequireToken(ctx)
	if p != nil {
		return "", 0, p
	}
	id, ok := parseCompanyID(raw)
	if !ok {
		return "", 0, httpapi.NotFound()
	}
	if s.catalog == nil {
		return "", 0, problem.Unavailable(kernel.ErrUnconfigured)
	}
	return token, id, nil
}

func (s *Service) listMyFollowedCompanies(ctx context.Context, in *listMyFollowedCompaniesInput) (*listMyFollowedCompaniesOutput, error) {
	if _, p := s.RequireActive(ctx); p != nil {
		return nil, p
	}
	token, p := httpapi.RequireToken(ctx)
	if p != nil {
		return nil, p
	}
	if s.catalog == nil {
		return nil, problem.Internal(kernel.ErrUnconfigured)
	}
	return s.followedCompanies(ctx, in, func(cursor string) ([]catalogclient.CompanyFollowRecord, string, error) {
		return s.catalog.ListMyCompanyFollows(ctx, token, cursor, companyFollowSweepPage)
	}, func(err error) error { return kernel.UpstreamProblem(err, false) })
}

func (s *Service) listUserFollowedCompanies(ctx context.Context, in *listUserFollowedCompaniesInput) (*listMyFollowedCompaniesOutput, error) {
	ownerID, ok := kernel.ParseWorkID(in.UserID)
	if !ok {
		return nil, httpapi.NotFound()
	}
	if s.Users == nil || s.catalog == nil {
		return nil, problem.Internal(kernel.ErrUnconfigured)
	}
	_, renderable, p := s.LookupOwner(ctx, int64(ownerID))
	if p != nil {
		return nil, p
	}
	user := kernel.CallerUser(ctx)
	isOwner := user != nil && user.ID == ownerID
	if !renderable && !isOwner {
		return nil, httpapi.NotFound()
	}
	page := &listMyFollowedCompaniesInput{Page: in.Page, Limit: in.Limit}
	if isOwner {
		return s.listMyFollowedCompanies(ctx, page)
	}
	return s.followedCompanies(ctx, page, func(cursor string) ([]catalogclient.CompanyFollowRecord, string, error) {
		return s.catalog.UserCompanyFollows(ctx, int64(ownerID), cursor, companyFollowSweepPage)
	}, mapCompanyFollowsErr)
}

func mapCompanyFollowsErr(err error) error {
	var api *catalogclient.UserAPIError
	if errors.As(err, &api) && api.Status == http.StatusForbidden && api.ProblemCode == catalogclient.CodeFollowedCompaniesPrivate {
		return problem.New(problem.CodeFollowedCompaniesPrivate, "The account keeps the companies it follows private.")
	}
	return kernel.UpstreamProblem(err, false)
}

type companyFollowPage func(cursor string) ([]catalogclient.CompanyFollowRecord, string, error)

func (s *Service) followedCompanies(ctx context.Context, in *listMyFollowedCompaniesInput, page companyFollowPage, mapErr func(error) error) (*listMyFollowedCompaniesOutput, error) {
	pg := kernel.BrowsePage(in.Page, in.Limit)
	if prob := pg.CheckDepth(); prob != nil {
		return nil, prob
	}
	rows, truncated, err := sweepCompanyFollows(page)
	if err != nil {
		return nil, mapErr(err)
	}
	byID, err := s.followedCompanySummaries(ctx, rows)
	if err != nil {
		return nil, err
	}
	visible := make([]FollowedCompany, 0, len(rows))
	for _, rec := range rows {
		sum, ok := byID[rec.CompanyID]
		if !ok {
			continue
		}
		visible = append(visible, FollowedCompany{
			Object:     "followed_company",
			Company:    sum,
			FollowedAt: followTimePtr(rec.CreatedAt),
		})
	}
	total, rel := len(visible), "eq"
	if truncated {
		rel = "gte"
	}
	items := []FollowedCompany{}
	if start := pg.Offset(); start < len(visible) {
		items = visible[start:min(start+pg.Limit, len(visible))]
	}
	return &listMyFollowedCompaniesOutput{Body: FollowedCompanyList{
		Object:        "list",
		Items:         items,
		Total:         total,
		TotalRelation: rel,
		IsTruncated:   truncated,
	}}, nil
}

func sweepCompanyFollows(page companyFollowPage) ([]catalogclient.CompanyFollowRecord, bool, error) {
	var all []catalogclient.CompanyFollowRecord
	cursor := ""
	for i := 0; i < companyFollowSweepPages; i++ {
		rows, next, err := page(cursor)
		if err != nil {
			return nil, false, err
		}
		all = append(all, rows...)
		if next == "" {
			return all, false, nil
		}
		cursor = next
	}
	return all, true, nil
}

func (s *Service) followedCompanySummaries(ctx context.Context, rows []catalogclient.CompanyFollowRecord) (map[int64]entityapiv1x.CompanySummary, error) {
	out := map[int64]entityapiv1x.CompanySummary{}
	if len(rows) == 0 {
		return out, nil
	}
	lister, ok := s.Works.(companyTaxonomy)
	if !ok {
		return nil, problem.Internal(kernel.ErrUnconfigured)
	}
	for start := 0; start < len(rows); start += companyFollowSweepPage {
		chunk := rows[start:min(start+companyFollowSweepPage, len(rows))]
		ids := make([]string, len(chunk))
		for i, row := range chunk {
			ids[i] = strconv.FormatInt(row.CompanyID, 10)
		}
		q := client.OpenPopulation(url.Values{"ids": {strings.Join(ids, ",")}})
		res, appErr := lister.CatalogTaxonomyList(ctx, "labels", q)
		if appErr != nil {
			return nil, problem.Unavailable(appErr)
		}
		if res == nil {
			continue
		}
		for i := range res.Items {
			sum, ok := entityapiv1x.CompanySummaryFromTaxonomy(s.Cdn, &res.Items[i])
			if !ok {
				slog.Warn("followed companies: unknown company_kind, row dropped", "company_id", res.Items[i].ID, "company_kind", res.Items[i].Kind)
				continue
			}
			id, ok := repr.ParseID(sum.ID)
			if !ok {
				continue
			}
			out[int64(id)] = sum
		}
	}
	return out, nil
}

func companyFollowState(id int64, following bool) CompanyFollowState {
	raw := repr.ID(int(id))
	return CompanyFollowState{
		Object:      "company_follow_state",
		ID:          raw,
		CompanyID:   raw,
		IsFollowing: following,
	}
}

func parseCompanyID(raw string) (int64, bool) {
	id, ok := kernel.ParseWorkID(raw)
	if !ok {
		return 0, false
	}
	return int64(id), true
}

func followTimePtr(raw string) *repr.DateTime {
	if raw == "" {
		return nil
	}
	if t, err := time.Parse(time.RFC3339Nano, raw); err == nil {
		stamp := repr.Timestamp(t)
		return &stamp
	}
	stamp := repr.DateTime(raw)
	return &stamp
}
