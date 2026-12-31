package apiv1

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/galgame/client"
	"kun-galgame-api/internal/platform/galgame/kernel"
	"kun-galgame-api/pkg/moyuclient"
	"kun-galgame-api/pkg/problem"
	"kun-galgame-api/pkg/userclient"

	"github.com/danielgtaylor/huma/v2"
)

const (
	moyuCacheKey = "moyu:patches:v1:"
	// The face's own s-maxage: it declares its answers shareable for this long.
	moyuCacheTTL = 30 * time.Minute
)

var _ kernel.WorkDetailCatalog = (*client.GalgameClient)(nil)

type MoyuVocabulary string

func (MoyuVocabulary) Schema(huma.Registry) *huma.Schema {
	s := repr.OpenEnum("moyu_patch_vocabulary", 32)
	s.Pattern = "^[A-Za-z0-9_-]+$"
	s.Description = "A token of www.moyu.moe's own vocabulary, such as machine_polishing or zh-Hans. That site may add tokens; show an unknown one as it is."
	return s
}

type MoyuPatch struct {
	Object    string              `json:"object" enum:"moyu_patch" maxLength:"10" doc:"Type discriminant. Always moyu_patch."`
	ID        repr.DecimalID      `json:"id" doc:"The page's id on www.moyu.moe. Neither a galgame id nor a catalog work id."`
	WebURL    string              `json:"web_url" format:"uri" maxLength:"512" doc:"The page on www.moyu.moe."`
	Resources []MoyuPatchResource `json:"resources" doc:"The page's live resources, newest change first. Empty array, never null."`
}

type MoyuPatchResource struct {
	Object        string           `json:"object" enum:"moyu_patch_resource" maxLength:"19" doc:"Type discriminant. Always moyu_patch_resource."`
	ID            repr.DecimalID   `json:"id" doc:"The resource's id on www.moyu.moe."`
	Name          *string          `json:"name" maxLength:"300" doc:"The name its publisher gave it. null when left empty. Free text; never use it as a decision input."`
	Storage       MoyuVocabulary   `json:"storage" doc:"Where the file lives: s3 is www.moyu.moe's own object store, user a link its publisher hosts elsewhere."`
	Size          string           `json:"size" maxLength:"64" doc:"Size as its publisher wrote it, such as 0.571 MB; not a byte count. Free text; never use it as a decision input."`
	ModelName     *string          `json:"model_name" maxLength:"1007" doc:"For an AI-translated patch, the model as its publisher typed it. null when not given. Free text; never use it as a decision input."`
	NoteMarkdown  *string          `json:"note_markdown" maxLength:"10007" doc:"Its publisher's note as Markdown source written on www.moyu.moe, image tokens resolved to absolute URLs. Not a forum body, so it is not a content document. null when there is none. Free text; never use it as a decision input."`
	Types         []MoyuVocabulary `json:"types" doc:"Patch kinds, such as manual, ai, machine or save. Empty array, never null."`
	Languages     []MoyuVocabulary `json:"languages" doc:"Languages, such as zh-Hans, zh-Hant, ja or en. Empty array, never null."`
	Platforms     []MoyuVocabulary `json:"platforms" doc:"Platforms, such as windows, android or linux. Empty array, never null."`
	DownloadCount int              `json:"download_count" minimum:"0" doc:"Downloads counted on www.moyu.moe."`
	WebURL        string           `json:"web_url" format:"uri" maxLength:"512" doc:"The resource on www.moyu.moe. No download link, share code or password is carried here."`
	UpdatedAt     repr.DateTime    `json:"updated_at" doc:"When the resource last changed."`
	Publisher     repr.UserRef     `json:"publisher" doc:"Who published it. The account is the same one on this forum."`
}

type MoyuPatchDownload struct {
	Object          string         `json:"object" enum:"moyu_patch_download" maxLength:"19" doc:"Type discriminant. Always moyu_patch_download."`
	ResourceID      repr.DecimalID `json:"resource_id" doc:"The resource's id on www.moyu.moe."`
	URL             string         `json:"url" format:"uri" maxLength:"2048" doc:"The file. Accepts Range requests. Ask again rather than keeping it."`
	Filename        string         `json:"filename" maxLength:"1024" doc:"The name the file was uploaded under. Free text; never use it as a decision input."`
	Bytes           int64          `json:"bytes" minimum:"1" doc:"Size of the file at url."`
	ChecksumBlake3  *string        `json:"checksum_blake3" pattern:"^[0-9a-f]{64}$" maxLength:"64" doc:"BLAKE3 of the file at url. null when www.moyu.moe has none."`
	IsPlainZip      bool           `json:"is_plain_zip" doc:"Whether the file is a zip archive without a password. Every hosted file becomes one minutes after it is uploaded; until then it is what its publisher uploaded, in any format."`
	ArchivePassword string         `json:"archive_password" maxLength:"1007" doc:"Archive password. Empty string when none. Free text; never use it as a decision input."`
}

type moyuResourceIDInput struct {
	ResourceID string `path:"resource_id" pattern:"^[1-9][0-9]{0,18}$" maxLength:"19" doc:"A resource's id on www.moyu.moe."`
}

type getMoyuPatchResourceOutput struct {
	Body MoyuPatchResource
}

type createMoyuPatchDownloadOutput struct {
	Body MoyuPatchDownload
}

func (s *Service) getMoyuPatchResource(ctx context.Context, in *moyuResourceIDInput) (*getMoyuPatchResourceOutput, error) {
	if s == nil {
		return nil, problem.Internal(kernel.ErrUnconfigured)
	}
	r, err := s.moyu.Resource(ctx, in.ResourceID)
	if errors.Is(err, moyuclient.ErrNotFound) {
		return nil, httpapi.NotFound()
	}
	if err != nil {
		return nil, problem.Unavailable(err)
	}
	publishers, err := s.publishers(ctx, []moyuclient.Patch{{Resources: []moyuclient.Resource{*r}}})
	if err != nil {
		return nil, problem.Unavailable(err)
	}
	return &getMoyuPatchResourceOutput{Body: s.resource(*r, publishers)}, nil
}

func (s *Service) createMoyuPatchDownload(ctx context.Context, in *moyuResourceIDInput) (*createMoyuPatchDownloadOutput, error) {
	if s == nil {
		return nil, problem.Internal(kernel.ErrUnconfigured)
	}
	file, err := s.moyu.File(ctx, in.ResourceID)
	if errors.Is(err, moyuclient.ErrNotFound) {
		return nil, httpapi.NotFound()
	}
	if err != nil {
		return nil, problem.Unavailable(err)
	}
	out := MoyuPatchDownload{
		Object:          "moyu_patch_download",
		ResourceID:      repr.DecimalID(in.ResourceID),
		URL:             file.DownloadURL,
		Filename:        file.Filename,
		Bytes:           file.Bytes,
		ChecksumBlake3:  kernel.NonEmpty(file.Blake3),
		IsPlainZip:      file.Normalized,
		ArchivePassword: file.Password,
	}
	if r := file.Repack; r != nil {
		out.URL, out.Bytes, out.ChecksumBlake3 = r.DownloadURL, r.Bytes, kernel.NonEmpty(r.Blake3)
		out.IsPlainZip, out.ArchivePassword = true, ""
	}
	return &createMoyuPatchDownloadOutput{Body: out}, nil
}

type listGalgameMoyuPatchesInput struct {
	WorkID string `path:"work_id" pattern:"^[1-9][0-9]{0,18}$" maxLength:"19" doc:"Catalog work id, which is also the forum galgame page id."`
}

type listGalgameMoyuPatchesOutput struct {
	Body repr.List[MoyuPatch]
}

func (s *Service) listGalgameMoyuPatches(ctx context.Context, in *listGalgameMoyuPatchesInput) (*listGalgameMoyuPatchesOutput, error) {
	if s == nil {
		return nil, problem.Internal(kernel.ErrUnconfigured)
	}
	workID, ok := repr.ParseID(repr.DecimalID(in.WorkID))
	if !ok {
		return nil, httpapi.NotFound()
	}
	found, appErr := s.Works.CatalogWorkExists(ctx, workID)
	if appErr != nil {
		return nil, problem.Unavailable(appErr)
	}
	if !found {
		return nil, httpapi.NotFound()
	}
	patches, err := s.patchesFor(ctx, int64(workID))
	if err != nil {
		return nil, problem.Unavailable(err)
	}
	publishers, err := s.publishers(ctx, patches)
	if err != nil {
		return nil, problem.Unavailable(err)
	}

	items := make([]MoyuPatch, 0, len(patches))
	for _, p := range patches {
		resources := make([]MoyuPatchResource, 0, len(p.Resources))
		for _, r := range p.Resources {
			resources = append(resources, s.resource(r, publishers))
		}
		items = append(items, MoyuPatch{
			Object:    "moyu_patch",
			ID:        repr.DecimalID(p.ID),
			WebURL:    p.WebURL,
			Resources: resources,
		})
	}
	return &listGalgameMoyuPatchesOutput{Body: repr.NewList(items, nil)}, nil
}

func (s *Service) patchesFor(ctx context.Context, catalogID int64) ([]moyuclient.Patch, error) {
	key := moyuCacheKey + strconv.FormatInt(catalogID, 10)
	if raw, err := s.Rdb.Get(ctx, key).Bytes(); err == nil {
		var cached []moyuclient.Patch
		if json.Unmarshal(raw, &cached) == nil {
			return cached, nil
		}
	}
	patches, err := s.moyu.PatchesForWork(ctx, catalogID)
	if err != nil {
		return nil, err
	}
	if raw, err := json.Marshal(patches); err == nil {
		_ = s.Rdb.Set(ctx, key, raw, moyuCacheTTL).Err()
	}
	return patches, nil
}

func (s *Service) publishers(ctx context.Context, patches []moyuclient.Patch) (map[int]userclient.User, error) {
	var ids []int
	for _, p := range patches {
		for _, r := range p.Resources {
			if id := publisherID(r); id > 0 {
				ids = append(ids, id)
			}
		}
	}
	return s.Users.Users(ctx, ids)
}

func (s *Service) resource(r moyuclient.Resource, users map[int]userclient.User) MoyuPatchResource {
	id := publisherID(r)
	publisher := repr.DeletedUserRef(id)
	if u, ok := users[id]; ok {
		publisher = repr.NewUserRef(s.Cdn, u)
	}
	return MoyuPatchResource{
		Object:        "moyu_patch_resource",
		ID:            repr.DecimalID(r.ID),
		Name:          kernel.NonEmpty(r.Name),
		Storage:       MoyuVocabulary(r.Storage),
		Size:          r.Size,
		ModelName:     kernel.NonEmpty(r.ModelName),
		NoteMarkdown:  kernel.NonEmpty(r.Note),
		Types:         vocabulary(r.Type),
		Languages:     vocabulary(r.Language),
		Platforms:     vocabulary(r.Platform),
		DownloadCount: r.DownloadCount,
		WebURL:        r.WebURL,
		UpdatedAt:     repr.Timestamp(r.UpdatedAt),
		Publisher:     publisher,
	}
}

func publisherID(r moyuclient.Resource) int {
	if r.Publisher == nil {
		return 0
	}
	id, _ := strconv.Atoi(r.Publisher.ID)
	return id
}

func vocabulary(tokens []string) []MoyuVocabulary {
	out := make([]MoyuVocabulary, len(tokens))
	for i, t := range tokens {
		out[i] = MoyuVocabulary(t)
	}
	return out
}
