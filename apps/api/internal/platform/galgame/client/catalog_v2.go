package client

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"kun-galgame-api/pkg/errors"
)

type v2Problem struct {
	Code          string `json:"code"`
	Title         string `json:"title"`
	Detail        string `json:"detail"`
	Status        int    `json:"status"`
	CurrentID     string `json:"current_id"`
	DeletedReason string `json:"deleted_reason"`
	DeletedAt     string `json:"deleted_at"`
}

// Both zero means the entity does not exist.
type Absence struct {
	MovedTo int64
	Deleted *Deletion
}

// Deletion is catalog's 410 ENTITY_DELETED. A deleted work can be restored, and
// comes back under the same id.
type Deletion struct {
	Reason string
	At     time.Time
}

func catalogOrigin(raw string) string {
	u := strings.TrimRight(strings.TrimSpace(raw), "/")
	for _, suf := range []string{"/api/v1", "/v2", "/v1"} {
		if strings.HasSuffix(u, suf) {
			return strings.TrimSuffix(u, suf)
		}
	}
	return u
}

// Catalog is read entirely over /v2. The /v1 family is being retired upstream,
// so nothing here may address it — a surviving caller does not degrade, it 404s
// the moment infra deletes the route.
//
// Reads lived on /v1 from 2026-08-26 to 2026-08-28 because v2 was then a strict
// subset: entity reprs were id+name with no include vocabulary, covers[].sexual
// was typed as a string so one field failed the whole record, and the limiter
// counted per client IP at 100/min regardless of key tier, which spent the
// backend's whole minute on one page view. Infra PRs #79/#81/#83/#84/#86 closed
// the field gaps and the limiter now honours the internal tier; each was
// re-verified against the running catalog before this flip, face by face,
// rather than taken from the report.

func (c *GalgameClient) doV2(ctx context.Context, method, path string, query url.Values, body any) (int, []byte, *errors.AppError) {
	v2Path := v2CatalogPath(path)
	q := v2CatalogQuery(path, query)
	var (
		status   int
		respBody []byte
		appErr   *errors.AppError
	)
	if method == http.MethodGet {
		status, respBody, appErr = c.getV2(ctx, v2Path, q)
	} else {
		status, respBody, appErr = c.doV2HTTP(ctx, method, v2Path, q, body)
	}
	if appErr != nil {
		return status, respBody, appErr
	}
	out := rewriteV2JSON(respBody, c.imageCDNBase)
	if method == http.MethodGet && status >= 200 && status < 300 {
		out = c.spliceV2Subface(ctx, path, v2Path, query, out)
	}
	return status, out, nil
}

func (c *GalgameClient) doV2HTTP(ctx context.Context, method, v2Path string, q url.Values, body any) (int, []byte, *errors.AppError) {
	reqURL := c.origin + v2Path
	if len(q) > 0 {
		reqURL += "?" + q.Encode()
	}
	var rdr io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return 0, nil, errors.ErrInternal("序列化请求失败")
		}
		rdr = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, reqURL, rdr)
	if err != nil {
		return 0, nil, errors.ErrInternal("创建请求失败")
	}
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		slog.Error("Galgame 服务请求失败 (传输层)",
			"method", req.Method, "url", req.URL.String(), "error", err)
		return 0, nil, errors.ErrInternal(fmt.Sprintf("Galgame 服务不可达: %v", err))
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, nil, errors.ErrInternal("读取 Galgame 响应失败")
	}
	return resp.StatusCode, respBody, nil
}

// v2 moved the character's works and the credit name's credits off their detail
// records onto their own cursor-paged sub-faces. They are spliced back into the
// parent here so the decoders and the thirteen call sites keep speaking v1's
// embedded block plus next_offset.
func (c *GalgameClient) spliceV2Subface(
	ctx context.Context, path, v2Path string, query url.Values, doc []byte,
) []byte {
	entity, ok := v2DetailEntity(v2Path)
	if !ok {
		return doc
	}
	var subface, block string
	switch {
	case entity == "characters" && includeHasToken(query, "works"):
		subface, block = "appearances", "works"
	case entity == "credit-names" && includeHasToken(query, "credits"):
		subface, block = "credits", "credits"
	default:
		return doc
	}

	// The sub-face applies the population gate itself, so it has to inherit the
	// parent's: a credits page fetched without nsfw=true answered 14 works where
	// the staff page shows 50, silently cutting every r18 credit off the roster.
	q := v2CatalogQuery(path, query)
	q.Del("include")
	q.Del("offset")
	q.Del("page")
	offset, _ := strconv.Atoi(query.Get("offset"))
	if offset > 0 {
		q.Set("cursor", encodeOffsetCursor(offset))
	}
	raw, appErr := c.getV2Raw(ctx, v2Path+"/"+subface, q)
	if appErr != nil {
		return doc
	}

	var page struct {
		Items      []json.RawMessage `json:"items"`
		NextCursor string            `json:"next_cursor"`
		Total      json.RawMessage   `json:"total"`
	}
	if json.Unmarshal(raw, &page) != nil {
		return doc
	}
	parent := map[string]json.RawMessage{}
	if json.Unmarshal(doc, &parent) != nil {
		return doc
	}
	items, err := json.Marshal(page.Items)
	if err != nil {
		return doc
	}
	parent[block] = items
	if next, ok := decodeOffsetCursor(page.NextCursor); ok {
		parent["next_offset"] = json.RawMessage(strconv.Itoa(next))
	}
	if len(page.Total) > 0 {
		parent["total"] = page.Total
	}
	out, err := json.Marshal(parent)
	if err != nil {
		return doc
	}
	return out
}

func (c *GalgameClient) getV2Raw(ctx context.Context, v2Path string, q url.Values) ([]byte, *errors.AppError) {
	status, body, appErr := c.getV2(ctx, v2Path, q)
	if appErr != nil {
		return nil, appErr
	}
	if status < 200 || status >= 300 {
		return nil, errors.New(errors.CodeBiz, "Galgame 资源不存在", status)
	}
	return rewriteV2JSON(body, c.imageCDNBase), nil
}

func includeHasToken(query url.Values, token string) bool {
	for _, want := range strings.Split(query.Get("include"), ",") {
		if strings.TrimSpace(want) == token {
			return true
		}
	}
	return false
}

// v2MergedInto reports the survivor of a merged entity. Catalog answers it two
// ways and both have been seen live: a problem+json ENTITY_MERGED, and a bare
// 301 whose body carries current_id.
func v2MergedInto(status int, raw []byte) (int64, bool) {
	var p v2Problem
	_ = json.Unmarshal(raw, &p)
	if p.Code == "ENTITY_MERGED" && p.CurrentID != "" {
		if id, err := strconv.ParseInt(p.CurrentID, 10, 64); err == nil && id != 0 {
			return id, true
		}
	}
	if status == http.StatusMovedPermanently {
		var moved struct {
			CurrentID json.Number `json:"current_id"`
		}
		if json.Unmarshal(raw, &moved) == nil {
			if id, err := moved.CurrentID.Int64(); err == nil && id != 0 {
				return id, true
			}
		}
	}
	return 0, false
}

func v2Deleted(status int, raw []byte) (Deletion, bool) {
	if status != http.StatusGone {
		return Deletion{}, false
	}
	var p v2Problem
	if json.Unmarshal(raw, &p) != nil || p.Code != "ENTITY_DELETED" {
		return Deletion{}, false
	}
	d := Deletion{Reason: p.DeletedReason}
	if at, err := time.Parse(time.RFC3339Nano, p.DeletedAt); err == nil {
		d.At = at.UTC()
	}
	return d, true
}

func (c *GalgameClient) v2Error(status int, raw []byte) *errors.AppError {
	var p v2Problem
	_ = json.Unmarshal(raw, &p)
	msg := cmp.Or(p.Detail, p.Title, fmt.Sprintf("Galgame 服务返回了非预期响应 (HTTP %d)", status))
	return errors.New(errors.CodeBiz, msg, status)
}
