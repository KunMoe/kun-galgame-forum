package client

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"net/http"
	"net/url"

	"kun-galgame-api/pkg/errors"
)

const worksFilterSearchPath = "/v2/catalog/works/search"

// WorksFilter is one node of catalog's works filter tree. Exactly one field is
// set: a branch (And, Or, Not) or a leaf.
type WorksFilter struct {
	And         []WorksFilter `json:"and,omitempty"`
	Or          []WorksFilter `json:"or,omitempty"`
	Not         *WorksFilter  `json:"not,omitempty"`
	TagID       string        `json:"tag_id,omitempty"`
	TagTree     string        `json:"tag_tree,omitempty"`
	CompanyID   string        `json:"company_id,omitempty"`
	Platform    string        `json:"platform,omitempty"`
	OLang       string        `json:"olang,omitempty"`
	PlaytimeMin *int          `json:"playtime_min,omitempty"`
	PlaytimeMax *int          `json:"playtime_max,omitempty"`
}

type worksFilterBody struct {
	Filter WorksFilter `json:"filter"`
}

// CatalogWorksFilterSearch is CatalogWorksSearch with a filter tree in the
// body. It keeps page= rather than turning it into a cursor: only page mode is
// promised a total on this operation.
func (c *GalgameClient) CatalogWorksFilterSearch(ctx context.Context, q url.Values, filter WorksFilter) (*CatalogWorksPage, *errors.AppError) {
	rest := maps.Clone(q)
	rest.Del("page")
	query := v2CatalogQuery("/catalog/works/search", rest)
	if page := q.Get("page"); page != "" {
		query.Set("page", page)
	}
	raw, err := json.Marshal(worksFilterBody{Filter: filter})
	if err != nil {
		return nil, errors.ErrInternal("序列化请求失败")
	}
	status, body, appErr := c.postV2Cached(ctx, worksFilterSearchPath, query, raw)
	if appErr != nil {
		return nil, appErr
	}
	if status < 200 || status >= 300 {
		return nil, c.v2Error(status, body)
	}
	data := rewriteBanners(rewriteV2JSON(body, c.imageCDNBase), c.imageCDNBase)
	var parsed catWorksSearchData
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, errors.ErrInternal("解析 Catalog 搜索响应失败")
	}
	return &CatalogWorksPage{Items: parsed.Items, Total: parsed.Total, Facets: parsed.Facets}, nil
}

func (c *GalgameClient) postV2Cached(ctx context.Context, v2Path string, q url.Values, body []byte) (int, []byte, *errors.AppError) {
	sum := sha256.Sum256(body)
	key := v2CacheKey(v2Path, q) + "#" + hex.EncodeToString(sum[:])
	if cached, ok := c.v2CacheGetKey(ctx, key); ok {
		return http.StatusOK, cached, nil
	}
	status, resp, appErr := c.doV2HTTP(ctx, http.MethodPost, v2Path, q, json.RawMessage(body))
	if appErr != nil {
		return status, resp, appErr
	}
	if status == http.StatusOK {
		c.v2CacheSetKey(ctx, key, v2CacheListTTL, resp)
	}
	return status, resp, nil
}
