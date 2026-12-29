package apiv1

import (
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"kun-galgame-api/internal/infrastructure/httpapi/collect"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/infrastructure/middleware"
	"kun-galgame-api/internal/platform/content"
	"kun-galgame-api/internal/platform/galgame/filesize"
	"kun-galgame-api/internal/platform/galgame/model"
	"kun-galgame-api/internal/platform/galgame/resourcerepr"
	"kun-galgame-api/internal/platform/galgame/resourcevocab"
	"kun-galgame-api/internal/platform/galgame/workrepr"
	"kun-galgame-api/internal/platform/storelink"
	"kun-galgame-api/pkg/perm"
	"kun-galgame-api/pkg/problem"
	"kun-galgame-api/pkg/userclient"
	"kun-galgame-api/pkg/utils"
)

const (
	maxTitle    = 200
	maxNote     = 10000
	maxCode     = 1007
	maxSize     = 64
	maxURLs     = 20
	minURLs     = 1
	maxURLLen   = 4096
	catalogCap  = 100
	previewLen  = 233
	includeRefs = "names,covers,refs"
	includeGate = "names,covers,refs,tags"
)

func notFound() *problem.Problem {
	return problem.New(problem.CodeNotFound, "Nothing visible exists at this URL.")
}

func validationFailed(fields ...problem.FieldError) *problem.Problem {
	return problem.New(problem.CodeValidationFailed, "The request is syntactically valid but semantically not.", fields...)
}

func permissionRequired() *problem.Problem {
	return problem.New(problem.CodePermissionRequired, "The token lacks the permission this decision needs.")
}

func contentRejected() *problem.Problem {
	return problem.New(problem.CodeContentRejected, "The trust-and-safety check refused the submitted text. Nothing was written.")
}

func selfLikeForbidden() *problem.Problem {
	return problem.New(problem.CodeSelfLikeForbidden, "Users cannot like their own topics, replies, comments or galgame resources.")
}

func resourcePublishBanned() *problem.Problem {
	return problem.New(problem.CodeResourcePublishBanned, "This work is banned from publishing download resources.")
}

func resourceHostedElsewhere() *problem.Problem {
	return problem.New(problem.CodeResourceHostedElsewhere, "This forum hosts download resources only for galgames whose original language is Japanese or Chinese. Doujin RPG, SLG, action and 3D games publish theirs on LetMoe.")
}

func tooShort(pointer string, min int) problem.FieldError {
	return problem.AtPointer(pointer, problem.ReasonTooShort, "too short once surrounding whitespace is removed", &problem.FieldParams{MinLength: &min})
}

func tooLong(pointer string, max int) problem.FieldError {
	return problem.AtPointer(pointer, problem.ReasonTooLong, "longer than the field allows", &problem.FieldParams{MaxLength: &max})
}

func tooMany(pointer string, max int) problem.FieldError {
	return problem.AtPointer(pointer, problem.ReasonTooManyItems, "more items than the field allows", &problem.FieldParams{MaxItems: &max})
}

func tooFew(pointer string, min int) problem.FieldError {
	return problem.AtPointer(pointer, problem.ReasonTooFewItems, "fewer items than the field allows", &problem.FieldParams{MinItems: &min})
}

func duplicateItem(pointer string) problem.FieldError {
	return problem.AtPointer(pointer, problem.ReasonDuplicateItem, "duplicate of an earlier item", nil)
}

func invalidFormat(pointer, detail string) problem.FieldError {
	return problem.AtPointer(pointer, problem.ReasonInvalidFormat, detail, nil)
}

func unknownValue(pointer string, allowed []string) problem.FieldError {
	a := allowed
	return problem.AtPointer(pointer, problem.ReasonUnknownValue, "not in this field's closed vocabulary", &problem.FieldParams{Allowed: &a})
}

func inconsistent(pointer, other string) problem.FieldError {
	return problem.AtPointer(pointer, problem.ReasonInconsistentWith, other, nil)
}

func notAllowed(pointer, detail string) problem.FieldError {
	return problem.AtPointer(pointer, problem.ReasonNotAllowedValue, detail, nil)
}

func parseID(raw string) (int, bool) {
	return repr.ParseID(repr.DecimalID(raw))
}

func pageOf(page, limit int) collect.PageNumber {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = defaultLimit
	}
	return collect.PageNumber{Page: page, Limit: limit}
}

func trimSpace(s string) string {
	return strings.TrimFunc(s, unicode.IsSpace)
}

func canEditResource(authorID int, user *middleware.UserInfo) bool {
	if user == nil {
		return false
	}
	return user.ID == authorID || user.Can(perm.ResourceEditAny)
}

func canDeleteResource(authorID int, user *middleware.UserInfo) bool {
	if user == nil {
		return false
	}
	return user.ID == authorID || user.Can(perm.ResourceDeleteAny)
}

func renderable(users map[int]userclient.User, id int) bool {
	u, ok := users[id]
	return ok && userclient.IsRenderable(u)
}

func stateOf(status int) string {
	if status == 1 {
		return "expired"
	}
	return "valid"
}

func versionToken(stored string) *string {
	tok, ok := resourcevocab.VersionTokens[strings.TrimSpace(stored)]
	if !ok {
		return nil
	}
	return &tok
}

func versionStored(token *string) string {
	if token == nil || *token == "" {
		return ""
	}
	return resourcevocab.StoredVersions[*token]
}

func languagesOf(r model.GalgameResource) []string {
	langs := []string(r.Languages)
	if len(langs) == 0 {
		langs = []string(resourcevocab.LegacyLanguage(r.Language))
	}
	if langs == nil {
		langs = []string{}
	}
	return langs
}

func platformsOf(r model.GalgameResource) (plats, runs []string) {
	plats, runs = []string(r.Platforms), []string(r.Runtimes)
	if len(plats) == 0 && len(runs) == 0 {
		p, rt := resourcevocab.LegacyPlatform(r.Platform)
		plats, runs = []string(p), []string(rt)
	}
	if plats == nil {
		plats = []string{}
	}
	if runs == nil {
		runs = []string{}
	}
	return plats, runs
}

func typedLangs(in []string) []resourcerepr.ResourceLanguage {
	out := make([]resourcerepr.ResourceLanguage, len(in))
	for i, v := range in {
		out[i] = resourcerepr.ResourceLanguage(v)
	}
	return out
}

func typedPlats(in []string) []resourcerepr.ResourcePlatform {
	out := make([]resourcerepr.ResourcePlatform, len(in))
	for i, v := range in {
		out[i] = resourcerepr.ResourcePlatform(v)
	}
	return out
}

func typedRuns(in []string) []resourcerepr.ResourceRuntime {
	out := make([]resourcerepr.ResourceRuntime, len(in))
	for i, v := range in {
		out[i] = resourcerepr.ResourceRuntime(v)
	}
	return out
}

func typedURLs(in []string) []resourcerepr.DownloadURL {
	if in == nil {
		in = []string{}
	}
	out := make([]resourcerepr.DownloadURL, len(in))
	for i, v := range in {
		out[i] = resourcerepr.DownloadURL(v)
	}
	return out
}

func typedProviders(in []string) []resourcerepr.ProviderName {
	if in == nil {
		in = []string{}
	}
	out := make([]resourcerepr.ProviderName, len(in))
	for i, v := range in {
		out[i] = resourcerepr.ProviderName(v)
	}
	return out
}

func strs[T ~string](in []T) []string {
	out := make([]string, len(in))
	for i, v := range in {
		out[i] = string(v)
	}
	return out
}

func uniqueVocab(pointer string, items []string, allowed []string, requiredMin int) ([]string, []problem.FieldError) {
	var errs []problem.FieldError
	if requiredMin > 0 && len(items) < requiredMin {
		return nil, []problem.FieldError{tooFew(pointer, requiredMin)}
	}
	out := make([]string, 0, len(items))
	seen := map[string]int{}
	for i, raw := range items {
		ptr := pointer + "/" + strconv.Itoa(i)
		v := trimSpace(raw)
		if v == "" {
			errs = append(errs, tooShort(ptr, 1))
			continue
		}
		if !slices.Contains(allowed, v) {
			errs = append(errs, unknownValue(ptr, allowed))
			continue
		}
		if _, ok := seen[v]; ok {
			errs = append(errs, duplicateItem(ptr))
			continue
		}
		seen[v] = i
		out = append(out, v)
	}
	return out, errs
}

func validateTitle(raw string, pointer string) (string, []problem.FieldError) {
	if strings.ContainsAny(raw, "\r\n\t") {
		return "", []problem.FieldError{invalidFormat(pointer, "must be a single line")}
	}
	t, ok := resourcevocab.Title(raw)
	if !ok {
		return "", []problem.FieldError{tooLong(pointer, maxTitle)}
	}
	return t, nil
}

func validateSize(raw string, pointer string) (string, []problem.FieldError) {
	size, ok := filesize.Parse(raw)
	if !ok {
		return "", []problem.FieldError{invalidFormat(pointer, "must be N[.NN] MB or GB")}
	}
	if utf8.RuneCountInString(size) > maxSize {
		return "", []problem.FieldError{tooLong(pointer, maxSize)}
	}
	return size, nil
}

func validateURLs(raw []resourcerepr.DownloadURL, required bool) ([]string, []problem.FieldError) {
	if raw == nil && !required {
		return nil, nil
	}
	if len(raw) > maxURLs {
		return nil, []problem.FieldError{tooMany("/download_urls", maxURLs)}
	}
	if len(raw) < minURLs {
		return nil, []problem.FieldError{tooFew("/download_urls", minURLs)}
	}
	var errs []problem.FieldError
	out := make([]string, 0, len(raw))
	for i, u := range raw {
		ptr := "/download_urls/" + strconv.Itoa(i)
		if utf8.RuneCountInString(string(u)) > maxURLLen {
			errs = append(errs, tooLong(ptr, maxURLLen))
			continue
		}
		if !utils.IsDownloadLink(string(u)) {
			errs = append(errs, invalidFormat(ptr, "must be an http, https, ftp, ftps, magnet, ed2k or thunder URL"))
			continue
		}
		if utils.IsQRCodeShareLink(string(u)) {
			errs = append(errs, problem.AtPointer(ptr, problem.ReasonNotAllowedValue,
				"a QR code image or a mini program link; send the plain-text share link", nil))
			continue
		}
		out = append(out, strings.TrimSpace(string(u)))
	}
	return out, errs
}

type axes struct {
	Type         string
	Title        string
	VersionLabel string
	Language     string
	Platform     string
	Languages    resourcevocab.Keys
	Platforms    resourcevocab.Keys
	Runtimes     resourcevocab.Keys
}

func validateAxes(typ string, langs, plats, runs []string, title string, typeRequired bool) (axes, []problem.FieldError) {
	var errs []problem.FieldError
	if typeRequired && typ == "" {
		errs = append(errs, problem.AtPointer("/resource_type", problem.ReasonRequired, "required", nil))
	} else if typ != "" && !slices.Contains(resourcevocab.TypeKeys, typ) {
		errs = append(errs, unknownValue("/resource_type", resourcevocab.TypeKeys))
	}
	if langs != nil {
		cleaned, lerrs := uniqueVocab("/resource_languages", langs, resourcevocab.LanguageKeys, 1)
		errs = append(errs, lerrs...)
		langs = cleaned
	}
	if plats != nil {
		cleaned, perrs := uniqueVocab("/resource_platforms", plats, resourcevocab.PlatformKeys, 0)
		errs = append(errs, perrs...)
		plats = cleaned
	}
	if runs != nil {
		cleaned, rerrs := uniqueVocab("/resource_runtimes", runs, resourcevocab.RuntimeKeys, 0)
		errs = append(errs, rerrs...)
		runs = cleaned
	}
	t, terrs := validateTitle(title, "/title")
	errs = append(errs, terrs...)
	if len(errs) > 0 {
		return axes{}, errs
	}
	if langs != nil && plats != nil && runs != nil {
		if len(plats) == 0 && len(runs) == 0 {
			errs = append(errs, inconsistent("/resource_platforms", "/resource_runtimes"))
		}
		if resourcevocab.HasRuntimeAxis(typ) && len(runs) == 0 {
			errs = append(errs, tooFew("/resource_runtimes", 1))
		}
		if typ != "" && !resourcevocab.HasRuntimeAxis(typ) && len(runs) > 0 {
			errs = append(errs, inconsistent("/resource_runtimes", "/resource_type"))
		}
	}
	if len(errs) > 0 {
		return axes{}, errs
	}
	out := axes{Type: typ, Title: t, Languages: langs, Platforms: plats, Runtimes: runs}
	if langs != nil {
		out.Language = resourcevocab.CompatLanguage(langs)
	}
	if plats != nil || runs != nil {
		out.Platform = resourcevocab.CompatPlatform(plats, runs)
	}
	return out, nil
}

func dlsiteOf(links storelink.Links) *workrepr.DlsiteOffer {
	return workrepr.DlsiteOf(links)
}

func linkURLs(links []model.GalgameResourceLink) []string {
	out := make([]string, len(links))
	for i, l := range links {
		out[i] = l.URL
	}
	return out
}

func expiredURLs(links []model.GalgameResourceLink) []resourcerepr.DownloadURL {
	out := []resourcerepr.DownloadURL{}
	for _, l := range links {
		if l.ExpiredAt != nil {
			out = append(out, resourcerepr.DownloadURL(l.URL))
		}
	}
	return out
}

func previewOf(links []string) string {
	if len(links) == 0 {
		return ""
	}
	runes := []rune(links[0])
	if len(runes) <= previewLen {
		return links[0]
	}
	return string(runes[:previewLen])
}

func fromRow(
	r model.GalgameResource,
	author userclient.User,
	work *repr.WorkRef,
	providers []string,
	doc content.ContentDocument,
	dlsite *workrepr.DlsiteOffer,
	viewer *resourcerepr.GalgameResourceViewer,
	cdn string,
) resourcerepr.GalgameResource {
	langs := languagesOf(r)
	plats, runs := platformsOf(r)
	out := resourcerepr.GalgameResource{
		Object: "galgame_resource", ID: repr.ID(r.ID), Work: work,
		Author:            repr.NewUserRef(cdn, author),
		ResourceType:      resourcevocab.CompatType(r.Type),
		ResourceLanguages: typedLangs(langs),
		ResourcePlatforms: typedPlats(plats),
		ResourceRuntimes:  typedRuns(runs),
		Title:             r.Title, VersionLabel: versionToken(r.VersionLabel), Size: r.Size,
		ProviderNames: typedProviders(providers), Content: doc, State: stateOf(r.Status),
		ViewCount: r.View, DownloadCount: r.Download, LikeCount: r.LikeCount, CommentCount: r.CommentCount,
		CreatedAt: repr.Timestamp(r.CreatedAt), UpdatedAt: repr.Timestamp(r.UpdatedAt),
		EditedAt: repr.TimestampPtr(r.Edited), Dlsite: dlsite, Viewer: viewer,
	}
	if out.ResourceLanguages == nil {
		out.ResourceLanguages = []resourcerepr.ResourceLanguage{}
	}
	return out
}
