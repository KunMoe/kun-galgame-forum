package websiterepr

import (
	"kun-galgame-api/internal/infrastructure/httpapi/repr"

	"github.com/danielgtaylor/huma/v2"
)

const LanguagePattern = `^[a-z]{2,3}(-[a-z0-9]{2,8})*$`

// SiteURL is one address of a website.
type SiteURL string

func (SiteURL) Schema(huma.Registry) *huma.Schema {
	n := 100
	return &huma.Schema{
		Type:        huma.TypeString,
		Format:      "uri",
		MaxLength:   &n,
		Description: "An http or https URL of at most 100 characters.",
	}
}

// Language is a BCP 47 tag in lower case, as stored. It is an open vocabulary:
// the tag set is the world's, not the forum's.
type Language string

func (Language) Schema(huma.Registry) *huma.Schema {
	s := repr.OpenEnum("bcp47_language_tag", 10)
	s.Pattern = LanguagePattern
	s.Description = "BCP 47 language tag of the site, lower case, such as zh-cn or ja-jp. An open vocabulary: show an unknown tag as it is."
	return s
}

type WebsiteCategoryRef struct {
	Object string         `json:"object" enum:"website_category" maxLength:"16" doc:"Type discriminant. Always website_category."`
	ID     repr.DecimalID `json:"id" doc:"Category id."`
	Slug   string         `json:"slug" pattern:"^[a-z0-9_-]+$" maxLength:"30" doc:"URL key of the category page /website-category/{slug}."`
	Label  string         `json:"label" maxLength:"30" doc:"Display name. Free text; never use it as a decision input."`
}

type WebsiteSummary struct {
	Object          string             `json:"object" enum:"website" maxLength:"7" doc:"Type discriminant. Always website."`
	ID              repr.DecimalID     `json:"id" doc:"Website id."`
	Host            string             `json:"host" pattern:"^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)+$" maxLength:"253" doc:"Main host name, lower case. It is the page address /website/{host} and can be renamed; refer to a website by id."`
	Title           string             `json:"title" maxLength:"233" doc:"Name of the site. Free text; never use it as a decision input."`
	Description     string             `json:"description" maxLength:"1000" doc:"Plain-text description; keep its line breaks. Free text; never use it as a decision input."`
	Icon            *repr.Image        `json:"icon" doc:"Site icon from the image service. null when the site has none there."`
	ExternalIconURL *string            `json:"external_icon_url" format:"uri" maxLength:"500" doc:"Third-party favicon URL for a site whose icon was never uploaded. null whenever icon is set. Transitional."`
	WebsiteCategory WebsiteCategoryRef `json:"website_category" doc:"Category the site is listed under."`
	IsNSFW          bool               `json:"is_nsfw" doc:"Whether the site is adult-oriented."`
	State           string             `json:"state" enum:"normal,unreachable,closed" maxLength:"11" doc:"normal: the site is up. unreachable: temporarily down. closed: shut down for good."`
	Score           int                `json:"score" minimum:"-2000" maximum:"400" doc:"Sum of the levels of the site's tags. May be negative."`
}
