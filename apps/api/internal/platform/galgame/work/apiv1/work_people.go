package apiv1

import (
	"cmp"
	"context"
	"log/slog"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/galgame/client"
	entityapiv1 "kun-galgame-api/internal/platform/galgame/entity/apiv1"
	"kun-galgame-api/internal/platform/galgame/workrepr"
)

func creditsOf(d *client.CatalogWorkDetail) []WorkCreditGroup {
	names := voicedNames(d)
	out := []WorkCreditGroup{}
	for _, g := range d.Credits {
		if g.RoleKey == "" || strings.ContainsAny(g.RoleKey, " \t\n") || utf8.RuneCountInString(g.RoleKey) > 64 {
			slog.Warn("work credits: role group dropped", "role_key", g.RoleKey)
			continue
		}
		people := []WorkCreditPerson{}
		at := map[int64]int{}
		for _, p := range g.Credits {
			i, seen := at[p.ID]
			if !seen {
				i = len(people)
				at[p.ID] = i
				people = append(people, WorkCreditPerson{
					CreditNameRef: entityapiv1.CreditNameRef{
						Object: "credit_name", ID: repr.ID(int(p.ID)),
						CatalogName: workrepr.Name(p.DisplayName, p.Latin, client.LocalizedValues(p.Localized)),
					},
					VoicedCharacters: []VoicedCharacter{},
				})
			}
			if name, ok := names[p.CharacterID]; ok && !slices.Contains(people[i].VoicedCharacters, name) {
				people[i].VoicedCharacters = append(people[i].VoicedCharacters, name)
			}
		}
		out = append(out, WorkCreditGroup{RoleKey: g.RoleKey, DisplayName: g.RoleName, People: people})
	}
	return out
}

func voicedNames(d *client.CatalogWorkDetail) map[int64]VoicedCharacter {
	out := map[int64]VoicedCharacter{}
	for _, c := range d.Characters {
		if c.Spoiler == 0 && c.DisplayName != "" && utf8.RuneCountInString(c.DisplayName) <= 512 {
			out[c.ID] = VoicedCharacter(c.DisplayName)
		}
	}
	return out
}

func charactersOf(ctx context.Context, d *client.CatalogWorkDetail, cdn string, includeNSFW bool) []WorkCharacter {
	out := []WorkCharacter{}
	for _, c := range d.Characters {
		kind := strings.ToLower(c.Kind)
		if !characterKinds[kind] {
			slog.Warn("work characters: unknown character_kind, row dropped", "character_id", c.ID, "character_kind", c.Kind)
			continue
		}
		voices := make([]entityapiv1.CreditNameRef, 0, len(c.Voices))
		for i := range c.Voices {
			v := &c.Voices[i]
			voices = append(voices, entityapiv1.CreditNameRef{
				Object: "credit_name", ID: repr.ID(int(v.ID)),
				CatalogName: workrepr.Name(v.DisplayName, v.Latin, client.LocalizedValues(v.Localized)),
				Lang:        workrepr.Lang(v.Lang),
			})
		}
		out = append(out, WorkCharacter{
			CharacterRef: entityapiv1.CharacterRef{
				Object: "character", ID: repr.ID(int(c.ID)),
				CatalogName: workrepr.Name(c.DisplayName, c.Latin, client.LocalizedValues(c.Localized)),
			},
			Image:         workrepr.GatedImageFromURL(cdn, c.Image, c.ImageMeta.Width, c.ImageMeta.Height, c.ImageMeta.Thumbhash, c.ImageSexual, includeNSFW),
			Figure:        workrepr.GatedImageFromURL(cdn, c.Figure, c.FigureMeta.Width, c.FigureMeta.Height, c.FigureMeta.Thumbhash, c.FigureSexual, includeNSFW),
			CharacterKind: kind,
			Spoiler:       spoilerOf(c.Spoiler),
			Voices:        voices,
		})
	}
	return out
}

func (s *Service) companiesOf(ctx context.Context, d *client.CatalogWorkDetail) []WorkCompany {
	type acc struct {
		id, workCount                      int64
		displayName, labelKind, kind, lang string
		roles                              []string
	}
	order := []int64{}
	byID := map[int64]*acc{}
	names := map[int64]repr.CatalogName{}
	for _, l := range d.Labels {
		a, ok := byID[l.ID]
		if !ok {
			a = &acc{
				id: l.ID, workCount: int64(l.WorkCount),
				displayName: l.DisplayName, labelKind: l.LabelKind, kind: l.Kind, lang: l.Lang,
			}
			byID[l.ID] = a
			order = append(order, l.ID)
			names[l.ID] = workrepr.Name(l.DisplayName, "", client.LocalizedValues(l.Localized))
		}
		role := l.AttributionRole()
		if attrRoles[role] {
			dup := false
			for _, r := range a.roles {
				if r == role {
					dup = true
					break
				}
			}
			if !dup {
				a.roles = append(a.roles, role)
			}
		}
	}
	out := make([]WorkCompany, 0, len(order))
	for _, id := range order {
		a := byID[id]
		roles := make([]AttributionRole, len(a.roles))
		for i, r := range a.roles {
			roles[i] = AttributionRole(r)
		}
		kind := "game_brand"
		if companyKinds[a.labelKind] {
			kind = a.labelKind
		} else if companyKinds[a.kind] {
			kind = a.kind
		}
		co := WorkCompany{
			CompanySummary: entityapiv1.CompanySummary{
				Object: "company", ID: repr.ID(int(id)), CatalogName: names[id],
				CompanyKind: kind, Aliases: []entityapiv1.AliasName{},
				CatalogWorkCount: max(int(a.workCount), 0),
			},
			Links:            []workrepr.CatalogLink{},
			AttributionRoles: roles,
			Lang:             workrepr.Lang(a.lang),
		}
		out = append(out, co)
	}
	detail := s.DetailCatalog()
	if detail == nil {
		return out
	}
	fillEach(len(out), func(i int) {
		id := order[i]
		if id <= 0 {
			return
		}
		rec, found, _, appErr := detail.CatalogLabel(ctx, strconv.FormatInt(id, 10))
		if appErr != nil || !found || rec == nil {
			return
		}
		co := &out[i]
		name := workrepr.Name(rec.DisplayName, rec.Latin, client.LocalizedValues(rec.Localized))
		co.CatalogName = name
		if companyKinds[rec.Kind] {
			co.CompanyKind = rec.Kind
		}
		co.Logo = workrepr.ImageFromHash(s.Cdn, rec.LogoHash)
		co.Aliases = aliasNames(rec.Aliases.Values(name.DisplayName))
		co.CatalogWorkCount = max(rec.WorkCount, 0)
		if lang := workrepr.Lang(rec.Lang); lang != nil {
			co.Lang = lang
		}
		links := []workrepr.CatalogLink{}
		for _, ln := range rec.Links {
			links = workrepr.AppendLink(links, ln)
		}
		co.Links = links
	})
	return out
}

func aliasNames(values []string) []entityapiv1.AliasName {
	out := make([]entityapiv1.AliasName, 0, len(values))
	for _, v := range values {
		if v != "" && len(v) <= 512 {
			out = append(out, entityapiv1.AliasName(v))
		}
	}
	return out
}

func (s *Service) enginesOf(ctx context.Context, d *client.CatalogWorkDetail) []entityapiv1.Engine {
	out := make([]entityapiv1.Engine, 0, len(d.Engines))
	for _, e := range d.Engines {
		out = append(out, entityapiv1.Engine{
			Object: "engine", ID: repr.ID(int(e.ID)),
			CatalogName:      workrepr.Name(cmp.Or(e.DisplayName, e.Name), "", client.LocalizedValues(e.Localized)),
			Aliases:          []entityapiv1.AliasName{},
			CatalogWorkCount: max(e.WorkCount, 0),
		})
	}
	detail := s.DetailCatalog()
	if detail == nil {
		return out
	}
	fillEach(len(out), func(i int) {
		id := d.Engines[i].ID
		if id <= 0 {
			return
		}
		rec, found, appErr := detail.CatalogEngine(ctx, strconv.FormatInt(id, 10))
		if appErr != nil || !found || rec == nil {
			return
		}
		eng := &out[i]
		name := workrepr.Name(cmp.Or(rec.DisplayName, rec.Name), "", client.LocalizedValues(rec.Localized))
		eng.CatalogName = name
		eng.Aliases = aliasNames(rec.Aliases.Values(name.DisplayName))
		eng.Description = rec.Description
		eng.CatalogWorkCount = max(rec.WorkCount, 0)
	})
	return out
}

func (s *Service) seriesOf(ctx context.Context, d *client.CatalogWorkDetail) []entityapiv1.SeriesSummary {
	out := make([]entityapiv1.SeriesSummary, 0, len(d.Series))
	for _, sr := range d.Series {
		out = append(out, entityapiv1.SeriesSummary{
			Object: "series", ID: repr.ID(int(sr.ID)),
			CatalogName: workrepr.Name(cmp.Or(sr.DisplayName, sr.Name), "", client.LocalizedValues(sr.Localized)),
			SampleWorks: []entityapiv1.SeriesSampleWork{},
		})
	}
	detail := s.DetailCatalog()
	if detail == nil {
		return out
	}
	fillEach(len(out), func(i int) {
		id := d.Series[i].ID
		if id <= 0 {
			return
		}
		card := &out[i]
		var series sync.WaitGroup
		series.Go(func() {
			rec, found, appErr := detail.CatalogSeries(ctx, strconv.FormatInt(id, 10))
			if appErr == nil && found && rec != nil {
				card.CatalogName = workrepr.Name(cmp.Or(rec.DisplayName, rec.Name), "", client.LocalizedValues(rec.Localized))
				card.HasNSFWWorks = rec.HasNSFW
				card.CatalogWorkCount = max(rec.WorkCount, 0)
			}
		})
		samples := entityapiv1.SeriesSummary{SampleWorks: []entityapiv1.SeriesSampleWork{}}
		series.Go(func() { s.fillSeriesSamples(ctx, int(id), &samples) })
		series.Wait()
		card.SampleWorks = samples.SampleWorks
		card.ListedWorkCount = samples.ListedWorkCount
	})
	return out
}

// fillEach runs fn for every index at once. The catalog reads behind a work
// page are independent, and one after another they added up past the 10s the
// server render waits for the API.
func fillEach(n int, fn func(i int)) {
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() { fn(i) })
	}
	wg.Wait()
}

func (s *Service) fillSeriesSamples(ctx context.Context, seriesID int, card *entityapiv1.SeriesSummary) {
	detail := s.DetailCatalog()
	if detail == nil || s.lists == nil {
		return
	}
	res, appErr := detail.CatalogWorksSearch(ctx, client.OpenPopulation(url.Values{
		"series_id": {strconv.Itoa(seriesID)},
		"page":      {"1"},
		"limit":     {"100"},
		"include":   {workrepr.RowInclude},
		"sort":      {"released_asc"},
	}))
	if appErr != nil || res == nil {
		return
	}
	rows := make([]client.CatalogWorkListItem, 0, len(res.Items))
	for i := range res.Items {
		if client.CatalogItemRenderable(&res.Items[i]) && res.Items[i].ID > 0 {
			rows = append(rows, res.Items[i])
		}
	}
	if len(rows) == 0 {
		return
	}
	listed := s.lists.ListedWorkIDs(ctx)
	for i := range rows {
		if _, ok := listed[int(rows[i].ID)]; !ok {
			continue
		}
		card.ListedWorkCount++
		if len(card.SampleWorks) < 5 {
			card.SampleWorks = append(card.SampleWorks, entityapiv1.SeriesSampleWork{
				WorkRef: workrepr.Ref(ctx, &rows[i], s.Cdn),
				Banner:  workrepr.Banner(&rows[i], s.Cdn),
			})
		}
	}
}
