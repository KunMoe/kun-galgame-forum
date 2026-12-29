package apiv1

import (
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/galgame/entityapiv1"
	"kun-galgame-api/internal/platform/galgame/workrepr"

	"github.com/danielgtaylor/huma/v2"
)

const defaultBrowseLimit = 24

type MonthNumber int

func (MonthNumber) Schema(huma.Registry) *huma.Schema {
	min, max := 1.0, 12.0
	return &huma.Schema{
		Type:        huma.TypeInteger,
		Minimum:     &min,
		Maximum:     &max,
		Format:      "int64",
		Description: "A calendar month 1–12.",
	}
}

type LibraryWorkSortToken string

func (LibraryWorkSortToken) Schema(huma.Registry) *huma.Schema {
	enum := []any{"popularity_desc", "released_desc", "released_asc", "updated_desc", "relevance_desc"}
	n := 15
	return &huma.Schema{
		Type:        huma.TypeString,
		Enum:        enum,
		MaxLength:   &n,
		Default:     "popularity_desc",
		Description: "Order. popularity: catalog popularity. released: release date. updated: last catalog edit. relevance: the search index's ranking.",
	}
}

var libraryWorkSorts = map[string]string{
	"popularity_desc": "popularity",
	"released_desc":   "released_desc",
	"released_asc":    "released_asc",
	"updated_desc":    "updated",
	"relevance_desc":  "relevance",
}

type listWorksInput struct {
	Page                  int                         `query:"page" minimum:"1" default:"1" doc:"1-based page number. page × limit may not exceed 10000."`
	Limit                 int                         `query:"limit" minimum:"1" maximum:"100" default:"24" doc:"Page size. 1–100, default 24. Values above 100 are rejected, not clamped."`
	Sort                  entityapiv1.WorkSortToken   `query:"sort" default:"resource_updated_desc"`
	ResourceType          workrepr.ResourceType       `query:"resource_type" doc:"Only works with at least one forum resource of this type. Omitted means no filter."`
	ResourcePlatforms     []workrepr.ResourcePlatform `query:"resource_platforms" doc:"Only works with at least one forum resource for any of these platforms. With resource_runtimes, a resource matching either one counts. Comma-separated. Omitted means no filter."`
	ResourceLanguages     []workrepr.ResourceLanguage `query:"resource_languages" doc:"Only works with at least one forum resource in any of these languages. Comma-separated. Omitted means no filter."`
	ResourceRuntimes      []workrepr.ResourceRuntime  `query:"resource_runtimes" doc:"Only works with at least one forum resource that runs through any of these runtimes. emulator matches every emulator runtime, including a resource whose uploader named none. With resource_platforms, a resource matching either one counts. Comma-separated. Omitted means no filter."`
	GameType              entityapiv1.GameTypeFilter  `query:"game_type"`
	ResourceProviders     []workrepr.ResourceProvider `query:"resource_providers" doc:"Only works with a resource hosted on any of these download hosts. Comma-separated. Omitted means no filter."`
	ExcludedSoleProviders []workrepr.ResourceProvider `query:"excluded_sole_providers" doc:"Only works whose resources are not hosted solely on these download hosts. Comma-separated. Omitted means no filter."`
	ReleasedFrom          string                      `query:"released_from" pattern:"^[0-9]{4}(-(0[1-9]|1[0-2]))?$" maxLength:"7" doc:"Released in or after this year (YYYY) or month (YYYY-MM)."`
	ReleasedTo            string                      `query:"released_to" pattern:"^[0-9]{4}(-(0[1-9]|1[0-2]))?$" maxLength:"7" doc:"Released in or before this year (YYYY) or month (YYYY-MM)."`
	ReleasedMonths        []MonthNumber               `query:"released_months" doc:"Only works whose release date falls in any of these months (1–12), any year. Comma-separated."`
	CollectedFrom         string                      `query:"collected_from" pattern:"^[0-9]{4}(-(0[1-9]|1[0-2]))?$" maxLength:"7" doc:"First listed on the forum in or after this year (YYYY) or month (YYYY-MM)."`
	CollectedTo           string                      `query:"collected_to" pattern:"^[0-9]{4}(-(0[1-9]|1[0-2]))?$" maxLength:"7" doc:"First listed on the forum in or before this year (YYYY) or month (YYYY-MM)."`
	CollectedMonths       []MonthNumber               `query:"collected_months" doc:"Only works first listed on the forum in any of these months (1–12), any year. Comma-separated."`
	MinRating             float64                     `query:"min_rating" minimum:"0" maximum:"10" doc:"Minimum Bayesian forum rating. 0 or omitted means no filter."`
	MinRatingCount        int                         `query:"min_rating_count" minimum:"0" doc:"Minimum number of forum ratings. 0 or omitted means no filter."`
	IncludeNSFW           bool                        `query:"include_nsfw" default:"false" doc:"When true, adult works are included. Default false. A work whose content_limit has not been synced yet counts as adult until it is."`
	IncludeResourceless   bool                        `query:"include_resourceless" default:"false" doc:"When true, published works with no forum resource are included. Default false. A resource-axis or host filter still requires a resource."`

	IncludeAllOriginalLanguages bool `query:"include_all_original_languages" default:"false" doc:"When true, works whose original language is neither Japanese nor Chinese are included. Default false. A work whose original language has not been synced yet is included either way."`

	workrepr.EntityFilterInput
	workrepr.TagExclusionInput
}

type listLibraryWorksInput struct {
	Page         int                  `query:"page" minimum:"1" default:"1" doc:"1-based page number. page × limit may not exceed 10000."`
	Limit        int                  `query:"limit" minimum:"1" maximum:"100" default:"24" doc:"Page size. 1–100, default 24. Values above 100 are rejected, not clamped."`
	Q            string               `query:"q" maxLength:"107" doc:"Search keywords. Omitted means the catalog browse population. Free text; never use it as a decision input."`
	Sort         LibraryWorkSortToken `query:"sort" default:"popularity_desc"`
	ReleasedFrom string               `query:"released_from" pattern:"^[0-9]{4}(-(0[1-9]|1[0-2]))?$" maxLength:"7" doc:"Released in or after this year (YYYY) or month (YYYY-MM)."`
	ReleasedTo   string               `query:"released_to" pattern:"^[0-9]{4}(-(0[1-9]|1[0-2]))?$" maxLength:"7" doc:"Released in or before this year (YYYY) or month (YYYY-MM)."`
	IncludeNSFW  bool                 `query:"include_nsfw" default:"false" doc:"When true, works this forum displays as adult are included. Default false."`

	IncludeAllOriginalLanguages bool `query:"include_all_original_languages" default:"false" doc:"When true, works whose original language is neither Japanese nor Chinese are included. Default false."`

	AnyTagIDs             []repr.DecimalID            `query:"any_tag_ids" maxItems:"10" doc:"Only works carrying at least one of these catalog tags. Comma-separated, at most 10. Omitted means no filter."`
	NoneTagIDs            []repr.DecimalID            `query:"none_tag_ids" maxItems:"10" doc:"Leaves out the works carrying any of these catalog tags. Comma-separated, at most 10. exclude_tag_ids carries the reader's standing tag blocks; this one narrows this list only. Omitted means no filter."`
	IncludeTagDescendants bool                        `query:"include_tag_descendants" default:"false" doc:"When true, each tag in tag_ids, any_tag_ids and none_tag_ids also stands for every tag below it in the tag hierarchy. Default false."`
	CompanyIDs            []repr.DecimalID            `query:"company_ids" maxItems:"10" doc:"Only works by at least one of these catalog companies. Comma-separated, at most 10. With company_id, a work must match both. Omitted means no filter."`
	Platforms             []workrepr.ResourcePlatform `query:"platforms" maxItems:"48" doc:"Only works released on any of these platforms, in the resource platform vocabulary. Comma-separated. Omitted means no filter."`
	OriginalLanguages     []OriginalLanguage          `query:"original_languages" maxItems:"6" doc:"Only works first released in any of these languages. Comma-separated. It narrows include_all_original_languages and never widens it: without that flag only ja, zh-hans and zh-hant can match. Omitted means no filter."`
	MinPlaytimeMinutes    int                         `query:"min_playtime_minutes" minimum:"0" maximum:"100000" doc:"Only works whose playtime is at least this many minutes. A work with no recorded playtime never matches a bound. 0 or omitted means no floor."`
	MaxPlaytimeMinutes    int                         `query:"max_playtime_minutes" minimum:"0" maximum:"100000" doc:"Only works whose playtime is at most this many minutes. A work with no recorded playtime never matches a bound. 0 or omitted means no ceiling."`

	workrepr.EntityFilterInput
	workrepr.TagExclusionInput
}

// catalogOriginalLanguages spells each tag as catalog stores it: catalog
// matches olang exactly, and the forum's vocabulary is lowercase.
var catalogOriginalLanguages = map[OriginalLanguage]string{
	"ja": "ja", "zh-hans": "zh-Hans", "zh-hant": "zh-Hant", "en": "en", "ko": "ko", "ru": "ru",
}

type OriginalLanguage string

func (OriginalLanguage) Schema(huma.Registry) *huma.Schema {
	n := 7
	return &huma.Schema{
		Type:        huma.TypeString,
		Enum:        []any{"ja", "zh-hans", "zh-hant", "en", "ko", "ru"},
		MaxLength:   &n,
		Description: "The language a work was first released in, as a lowercase BCP 47 tag.",
	}
}

type listWorkCollectedMonthsInput struct {
	IncludeNSFW bool `query:"include_nsfw" default:"false" doc:"When true, months that only hold adult works are included. Default false."`
}

type WorkCollectedMonth struct {
	Year  int `json:"year" minimum:"1" maximum:"9999" format:"int64" doc:"Calendar year the works were first listed on the forum."`
	Month int `json:"month" minimum:"1" maximum:"12" format:"int64" doc:"Calendar month 1–12."`
}

type WorkCollectedMonths struct {
	Object string               `json:"object" enum:"work_collected_months" maxLength:"21" doc:"Type discriminant. Always work_collected_months."`
	Items  []WorkCollectedMonth `json:"items" doc:"Months that have at least one published work with a forum resource, newest year first then month ascending. Empty array, never null."`
}
