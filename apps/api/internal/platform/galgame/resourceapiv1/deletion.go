package apiv1

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/collect"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/galgame/repository"
	"kun-galgame-api/internal/platform/galgame/resourcevocab"
	"kun-galgame-api/pkg/problem"
	"kun-galgame-api/pkg/userclient"

	"github.com/danielgtaylor/huma/v2"

	"kun-galgame-api/internal/platform/moemoepoint"
)

const removalNoticeNameLimit = 40

var noticeZone = time.FixedZone("CST", 8*60*60)

type deleteResourceInput struct {
	ResourceID string `path:"resource_id" pattern:"^[1-9][0-9]{0,18}$" maxLength:"19" doc:"Resource id."`
	Reason     string `query:"reason" maxLength:"140" doc:"Why the resource is deleted, at most 140 characters. Kept in the deletion record; when the caller is not the uploader it is also sent to the uploader. Absent or blank means none. Surrounding whitespace is trimmed. Free text; never use it as a decision input."`
}

type GalgameResourceDeletion struct {
	Object            string         `json:"object" enum:"galgame_resource_deletion" maxLength:"25" doc:"Type discriminant. Always galgame_resource_deletion."`
	ID                repr.DecimalID `json:"id" doc:"Deletion record id."`
	ResourceID        repr.DecimalID `json:"resource_id" doc:"Id the deleted resource had."`
	WorkID            repr.DecimalID `json:"work_id" doc:"Work the resource was on."`
	Work              *repr.WorkRef  `json:"work" doc:"That work's name and cover. null when catalog does not render it now or could not be reached."`
	Uploader          repr.UserRef   `json:"uploader" doc:"Who published the resource."`
	Actor             repr.UserRef   `json:"actor" doc:"Who deleted it. The same user as uploader when uploaders deleted their own resource."`
	DeletionReason    *string        `json:"deletion_reason" maxLength:"140" doc:"The reason the deleter gave. null when none was given. Free text; never use it as a decision input."`
	ResourceType      string         `json:"resource_type" enum:"game,patch,collection,crack_fix,mod,tool,walkthrough,ost,voice,cg,wallpaper,artbook,video,other" maxLength:"11" doc:"Kind of download."`
	Title             string         `json:"title" maxLength:"200" doc:"The resource's title. Empty string when it had none. Free text; never use it as a decision input."`
	Size              string         `json:"size" maxLength:"64" doc:"Size as the uploader wrote it. Free text; never use it as a decision input."`
	ContentMarkdown   string         `json:"content_markdown" maxLength:"10000" doc:"The note as it was stored. Empty string when there was none. Free text; never use it as a decision input."`
	DownloadURLs      []DownloadURL  `json:"download_urls" maxItems:"20" doc:"The download links as they were, in row order. Empty array, never null."`
	ResourceCreatedAt repr.DateTime  `json:"resource_created_at" doc:"When the resource was published."`
	DeletedAt         repr.DateTime  `json:"deleted_at" doc:"When it was deleted."`
}

type listDeletionsInput struct {
	collect.PageNumber
	UploaderID string `query:"uploader_id" pattern:"^[1-9][0-9]{0,18}$" maxLength:"19" doc:"Only resources this user published."`
	WorkID     string `query:"work_id" pattern:"^[1-9][0-9]{0,18}$" maxLength:"19" doc:"Only resources of this work."`
}

type listDeletionsOutput struct {
	Body repr.PageList[GalgameResourceDeletion]
}

func registerDeletions(api huma.API, svc *Service) {
	huma.Register(api, httpapi.Required(huma.Operation{
		OperationID: "listGalgameResourceDeletions",
		Method:      http.MethodGet,
		Path:        "/admin/galgame-resource-deletions",
		Summary:     "List galgame resource deletions",
		Description: "Every resource deleted through deleteGalgameResource since the record began (migration 235), newest first: what it was, who published it, who deleted it and the reason given. " +
			"uploader_id and work_id narrow the list. A page-number collection: page × limit may not exceed 10000. Admins only.",
		Tags: []string{"admin"},
		Responses: problemResponses(map[int]string{
			403: "PERMISSION_REQUIRED when the caller is not an admin.",
		}),
	}), svc.listGalgameResourceDeletions)
}

func (s *Service) listGalgameResourceDeletions(ctx context.Context, in *listDeletionsInput) (*listDeletionsOutput, error) {
	if p := s.ready(); p != nil {
		return nil, p
	}
	if u := httpapi.User(ctx); u == nil || !u.CanAdminister() {
		return nil, permissionRequired()
	}
	if p := in.CheckDepth(); p != nil {
		return nil, p
	}
	uploaderID, _ := parseID(in.UploaderID)
	workID, _ := parseID(in.WorkID)
	rows, total, err := s.store.ListDeletions(uploaderID, workID, in.Offset(), in.Limit)
	if err != nil {
		return nil, problem.Internal(err)
	}
	userIDs := make([]int, 0, 2*len(rows))
	workIDs := make([]int, 0, len(rows))
	for _, r := range rows {
		userIDs = append(userIDs, r.UploaderID, r.ActorID)
		workIDs = append(workIDs, r.WorkID)
	}
	users, p := s.lookupUsers(ctx, userIDs)
	if p != nil {
		return nil, p
	}
	works := map[int]repr.WorkRef{}
	if catRows, p := s.catalogRows(ctx, workIDs); p == nil {
		works = s.workRefs(ctx, catRows, workIDs)
	}
	items := make([]GalgameResourceDeletion, 0, len(rows))
	for _, r := range rows {
		items = append(items, s.deletionOf(r, users, works))
	}
	return &listDeletionsOutput{Body: repr.NewPageList(items, int(total), "eq")}, nil
}

func (s *Service) deletionOf(r repository.ResourceDeletion, users map[int]userclient.User, works map[int]repr.WorkRef) GalgameResourceDeletion {
	ref := func(id int) repr.UserRef {
		if u, ok := users[id]; ok {
			return repr.NewUserRef(s.cdn, u)
		}
		return repr.DeletedUserRef(id)
	}
	urls := make([]DownloadURL, len(r.Snapshot.Links))
	for i, u := range r.Snapshot.Links {
		urls[i] = DownloadURL(u)
	}
	out := GalgameResourceDeletion{
		Object: "galgame_resource_deletion", ID: repr.ID(int(r.ID)),
		ResourceID: repr.ID(r.ResourceID), WorkID: repr.ID(r.WorkID),
		Uploader: ref(r.UploaderID), Actor: ref(r.ActorID), DeletionReason: r.Reason,
		ResourceType: resourcevocab.CompatType(r.Snapshot.Type),
		Title:        r.Snapshot.Title, Size: r.Snapshot.Size, ContentMarkdown: r.Snapshot.Note,
		DownloadURLs:      urls,
		ResourceCreatedAt: repr.Timestamp(r.Snapshot.Created),
		DeletedAt:         repr.Timestamp(r.CreatedAt),
	}
	if w, ok := works[r.WorkID]; ok {
		out.Work = &w
	}
	return out
}

func (s *Service) workName(ctx context.Context, workID int) string {
	if cat := s.catalog(); cat != nil {
		rows, appErr := cat.CatalogRowsByWorkIDs(ctx, []int{workID}, "", "all")
		if row, ok := rows[workID]; appErr == nil && ok {
			if name, _ := row.Names(ctx); name != "" {
				return name
			}
		}
	}
	return "作品 " + strconv.Itoa(workID)
}

func removalNotice(workName string, publishedAt time.Time, reason *string) string {
	name := []rune(strings.TrimSpace(workName))
	if len(name) > removalNoticeNameLimit {
		name = append(name[:removalNoticeNameLimit-1], '…')
	}
	notice := fmt.Sprintf("您于 %s 在《%s》发布的资源已被管理员删除，发布时获得的 %d 萌萌点已扣回。",
		publishedAt.In(noticeZone).Format("2006-01-02"), string(name), moemoepoint.RewardCreateResource)
	if reason != nil {
		notice += "原因：" + *reason
	}
	return notice
}

func optionalReason(raw string) *string {
	if r := trimSpace(raw); r != "" {
		return &r
	}
	return nil
}
