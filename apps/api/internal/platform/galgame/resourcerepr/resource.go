package resourcerepr

import (
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/content"
	"kun-galgame-api/internal/platform/galgame/resourcevocab"
	"kun-galgame-api/internal/platform/galgame/workrepr"

	"github.com/danielgtaylor/huma/v2"
)

const downloadURLPattern = "^(https?|ftps?|magnet|ed2k|thunder):"

type ResourceLanguage string

func (ResourceLanguage) Schema(huma.Registry) *huma.Schema {
	n := 5
	return &huma.Schema{
		Type:        huma.TypeString,
		Enum:        []any{"zh-cn", "zh-tw", "ja-jp", "en-us", "other"},
		MaxLength:   &n,
		Description: "A resource language. Lower-case BCP 47, plus other.",
	}
}

type ResourcePlatform string

func (ResourcePlatform) Schema(huma.Registry) *huma.Schema {
	n := 3
	enum := make([]any, len(resourcevocab.PlatformKeys))
	for i, k := range resourcevocab.PlatformKeys {
		enum[i] = k
	}
	return &huma.Schema{
		Type:        huma.TypeString,
		Enum:        enum,
		MaxLength:   &n,
		Description: "A resource platform token, such as win or and.",
	}
}

type ResourceRuntime string

func (ResourceRuntime) Schema(huma.Registry) *huma.Schema {
	n := 13
	enum := make([]any, len(resourcevocab.RuntimeKeys))
	for i, k := range resourcevocab.RuntimeKeys {
		enum[i] = k
	}
	return &huma.Schema{
		Type:        huma.TypeString,
		Enum:        enum,
		MaxLength:   &n,
		Description: "A resource runtime token, such as native-win. Lower-case kebab-case, plus other.",
	}
}

type DownloadURL string

func (DownloadURL) Schema(huma.Registry) *huma.Schema {
	n := 4096
	return &huma.Schema{
		Type:        huma.TypeString,
		MaxLength:   &n,
		Pattern:     downloadURLPattern,
		Description: "A download URL: http, https, ftp, ftps, magnet, ed2k or thunder, at most 4096 characters. A link to an image file (a picture of a netdisk's QR code) or to a WeChat mini program is refused with NOT_ALLOWED_VALUE: publish the plain-text share link.",
	}
}

type ProviderName string

func (ProviderName) Schema(huma.Registry) *huma.Schema {
	n := 256
	return &huma.Schema{
		Type:        huma.TypeString,
		MaxLength:   &n,
		Description: "A known provider's display label, or the URL's host when the provider is not known. Free text; never use it as a decision input.",
	}
}

type GalgameResource struct {
	Object            string                  `json:"object" enum:"galgame_resource" maxLength:"16" doc:"Type discriminant. Always galgame_resource."`
	ID                repr.DecimalID          `json:"id" doc:"Resource id."`
	Work              *repr.WorkRef           `json:"work" doc:"The work this resource belongs to. Never null on this face; nullable to match WorkRef elsewhere."`
	Author            repr.UserRef            `json:"author" doc:"Uploader of the resource."`
	ResourceType      string                  `json:"resource_type" enum:"game,patch,collection,crack_fix,mod,tool,walkthrough,ost,voice,cg,wallpaper,artbook,video,other" maxLength:"11" doc:"Kind of download."`
	ResourceLanguages []ResourceLanguage      `json:"resource_languages" minItems:"1" doc:"Languages of the resource. Never empty, never null."`
	ResourcePlatforms []ResourcePlatform      `json:"resource_platforms" doc:"Platforms of the resource. Empty array when only runtimes apply. Never null."`
	ResourceRuntimes  []ResourceRuntime       `json:"resource_runtimes" doc:"Runtimes of the resource. Empty array when none. Never null."`
	Title             string                  `json:"title" maxLength:"200" doc:"Optional title. Empty string when none. Free text; never use it as a decision input."`
	VersionLabel      *string                 `json:"version_label" enum:"official_latest,stable,mirror,localized,unknown" maxLength:"15" doc:"Version token. null when none."`
	Size              string                  `json:"size" maxLength:"64" doc:"Size as the uploader wrote it, such as 1.5 GB. Free text; never use it as a decision input."`
	ProviderNames     []ProviderName          `json:"provider_names" doc:"Where the download URLs point, one entry per distinct name: the display label of a known provider, otherwise the URL's host. Empty array, never null."`
	Content           content.ContentDocument `json:"content" doc:"Note as a Markdown document. An empty document when there is no note."`
	State             string                  `json:"state" enum:"valid,expired" maxLength:"7" doc:"Whether the links are currently treated as working."`
	ViewCount         int                     `json:"view_count" minimum:"0" doc:"Lifetime view count."`
	DownloadCount     int                     `json:"download_count" minimum:"0" doc:"Times download secrets were issued."`
	LikeCount         int                     `json:"like_count" minimum:"0" doc:"Number of likes."`
	CommentCount      int                     `json:"comment_count" minimum:"0" doc:"Comments on the resource's wall."`
	CreatedAt         repr.DateTime           `json:"created_at" doc:"Creation time."`
	UpdatedAt         repr.DateTime           `json:"updated_at" doc:"Time of the latest write to the row."`
	EditedAt          *repr.DateTime          `json:"edited_at" doc:"Time of the latest edit. null when never edited."`
	Dlsite            *workrepr.DlsiteOffer   `json:"dlsite" doc:"DLsite purchase offer for the work. null when there is no DLsite workno."`
	Viewer            *GalgameResourceViewer  `json:"viewer" doc:"The caller's own state. null for an anonymous caller."`
}

type GalgameResourceViewer struct {
	HasLiked  bool `json:"has_liked" doc:"Whether the caller liked this resource."`
	CanEdit   bool `json:"can_edit" doc:"Whether the caller may edit this resource. Requests authenticated with a Bearer token never carry staff powers."`
	CanDelete bool `json:"can_delete" doc:"Whether the caller may delete this resource. Requests authenticated with a Bearer token never carry staff powers."`
}
