package apiv1

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"kun-galgame-api/internal/infrastructure/httpapi"
	"kun-galgame-api/internal/infrastructure/httpapi/repr"
	"kun-galgame-api/internal/platform/content"
	userapiv1 "kun-galgame-api/internal/platform/user/apiv1"
	"kun-galgame-api/pkg/trustclient"
	"kun-galgame-api/pkg/userclient"
)

var ErrSubjectGone = errors.New("trust subject no longer exists")

// Subject is what a resolver reads for one piece of content, hidden or not.
type Subject struct {
	Hidden      bool
	Deleted     bool
	Title       string
	Markdown    string
	Path        string
	ParentTitle string
	ParentPath  string
	AuthorID    int
	CreatedAt   time.Time
}

type SubjectResolver func(ctx context.Context, id int) (Subject, error)

type Subjects map[string]SubjectResolver

// ThreadPost is one post a reviewer reads a subject against: the topic a
// reply sits in, the reply a comment is under, the comment it answers.
type ThreadPost struct {
	Role      string
	Hidden    bool
	Deleted   bool
	Title     string
	Floor     int
	Markdown  string
	Path      string
	AuthorID  int
	CreatedAt time.Time
}

type ThreadResolver func(ctx context.Context, id int) ([]ThreadPost, error)

type Threads map[string]ThreadResolver

type Profiles interface {
	ModerationProfile(ctx context.Context, userID int) (*userapiv1.UserProfile, bool, error)
}

type Converter interface {
	Convert(ctx context.Context, sources []string) ([]content.ContentDocument, error)
}

const (
	previewRunes       = 200
	previewConcurrency = 6
	maxThreadPosts     = 8
)

func (s *Service) WithSubjects(subjects Subjects, profiles Profiles, convert Converter) *Service {
	if s != nil {
		s.subjects, s.profiles, s.convert = subjects, profiles, convert
	}
	return s
}

func (s *Service) WithThreads(threads Threads) *Service {
	if s != nil {
		s.threads = threads
	}
	return s
}

// resolved is one read of a subject. readable is false when the forum has no
// resolver for the kind or the read failed; gone when the content no longer
// exists.
type resolved struct {
	sub      Subject
	readable bool
	gone     bool
}

func (s *Service) resolve(ctx context.Context, kind, rawID string) resolved {
	resolve, ok := s.subjects[kind]
	if !ok {
		return resolved{}
	}
	id, err := strconv.Atoi(rawID)
	if err != nil || id < 1 {
		return resolved{}
	}
	sub, err := resolve(ctx, id)
	if errors.Is(err, ErrSubjectGone) {
		return resolved{readable: true, gone: true}
	}
	if err != nil {
		slog.Warn("trust v1: review subject not read", "kind", kind, "id", id, "error", err)
		return resolved{}
	}
	return resolved{sub: sub, readable: true}
}

func (r resolved) state() string {
	switch {
	case r.gone:
		return "gone"
	case r.sub.Deleted:
		return "deleted"
	case r.sub.Hidden:
		return "hidden"
	}
	return "visible"
}

func (s *Service) subject(ctx context.Context, kind, rawID string, r resolved) *ReviewSubject {
	if !r.readable {
		return nil
	}
	out := &ReviewSubject{
		Object: "review_subject", State: r.state(),
		Content: content.NewDocument(content.Blocks{}), Thread: []ReviewThreadPost{},
	}
	if r.gone {
		return out
	}
	sub := r.sub
	if title := truncate(&sub.Title, 512); title != nil {
		out.Title = *title
	}
	out.PagePath = nonEmpty(sub.Path)
	out.ParentTitle = truncate(nonEmpty(sub.ParentTitle), 512)
	out.ParentPath = nonEmpty(sub.ParentPath)
	if !sub.CreatedAt.IsZero() {
		t := repr.Timestamp(sub.CreatedAt)
		out.AuthoredAt = &t
	}

	posts := s.thread(ctx, kind, rawID)
	sources := make([]string, 0, len(posts)+1)
	sources = append(sources, sub.Markdown)
	for _, p := range posts {
		sources = append(sources, p.Markdown)
	}
	docs := s.convertAll(ctx, kind, rawID, sources)
	out.Content = docs[0]
	out.Thread = s.threadPosts(ctx, posts, docs[1:])
	return out
}

func (s *Service) thread(ctx context.Context, kind, rawID string) []ThreadPost {
	resolve, ok := s.threads[kind]
	if !ok {
		return nil
	}
	id, err := strconv.Atoi(rawID)
	if err != nil || id < 1 {
		return nil
	}
	posts, err := resolve(ctx, id)
	if err != nil {
		if !errors.Is(err, ErrSubjectGone) {
			slog.Warn("trust v1: review thread not read", "kind", kind, "id", id, "error", err)
		}
		return nil
	}
	if len(posts) > maxThreadPosts {
		posts = posts[len(posts)-maxThreadPosts:]
	}
	return posts
}

// convertAll converts every non-empty source in one call; a source that is
// empty, or that the converter could not convert, becomes an empty document.
func (s *Service) convertAll(ctx context.Context, kind, rawID string, sources []string) []content.ContentDocument {
	out := make([]content.ContentDocument, len(sources))
	for i := range out {
		out[i] = content.NewDocument(content.Blocks{})
	}
	if s.convert == nil {
		return out
	}
	var batch []string
	var at []int
	for i, src := range sources {
		if src != "" {
			batch = append(batch, src)
			at = append(at, i)
		}
	}
	if len(batch) == 0 {
		return out
	}
	docs, err := s.convert.Convert(ctx, batch)
	if err != nil || len(docs) != len(batch) {
		slog.Warn("trust v1: review subject body not converted", "kind", kind, "id", rawID, "error", err)
		return out
	}
	for j, i := range at {
		out[i] = docs[j]
	}
	return out
}

func (s *Service) threadPosts(ctx context.Context, posts []ThreadPost, docs []content.ContentDocument) []ReviewThreadPost {
	out := make([]ReviewThreadPost, 0, len(posts))
	if len(posts) == 0 {
		return out
	}
	ids := make([]int, 0, len(posts))
	for _, p := range posts {
		if p.AuthorID > 0 {
			ids = append(ids, p.AuthorID)
		}
	}
	users, err := s.users.Users(ctx, ids)
	if err != nil {
		slog.Warn("trust v1: review thread authors not read", "error", err)
	}
	for i, p := range posts {
		post := ReviewThreadPost{
			Object: "review_thread_post", ThreadRole: p.Role, State: "visible",
			Content: docs[i], Author: repr.DeletedUserRef(p.AuthorID), PagePath: nonEmpty(p.Path),
		}
		if u, ok := users[p.AuthorID]; ok {
			post.Author = repr.NewUserRef(s.cdn, u)
		}
		switch {
		case p.Deleted:
			post.State = "deleted"
		case p.Hidden:
			post.State = "hidden"
		}
		if title := truncate(&p.Title, 512); title != nil {
			post.Title = *title
		}
		if p.Floor > 0 {
			floor := p.Floor
			post.PostFloor = &floor
		}
		if !p.CreatedAt.IsZero() {
			t := repr.Timestamp(p.CreatedAt)
			post.AuthoredAt = &t
		}
		out = append(out, post)
	}
	return out
}

// authorRef names an author the account service knows; one it did not return
// is a deleted account, unless the lookup itself failed.
func (s *Service) authorRef(id int, users map[int]userclient.User, looked bool) *repr.UserRef {
	if id < 1 {
		return nil
	}
	if u, ok := users[id]; ok {
		ref := repr.NewUserRef(s.cdn, u)
		return &ref
	}
	if !looked {
		return nil
	}
	ref := repr.DeletedUserRef(id)
	return &ref
}

func (s *Service) preview(r resolved, authorID int, users map[int]userclient.User, looked bool) *ReviewPreview {
	if !r.readable {
		return nil
	}
	out := &ReviewPreview{Object: "review_preview", State: r.state()}
	if r.gone {
		return out
	}
	if title := truncate(&r.sub.Title, 512); title != nil {
		out.Title = *title
	}
	if r.sub.Markdown != "" {
		out.Excerpt = content.PlainText(r.sub.Markdown, previewRunes)
	}
	out.ParentTitle = truncate(nonEmpty(r.sub.ParentTitle), 512)
	out.Creator = s.authorRef(authorID, users, looked)
	return out
}

// previews reads the subject of every item on a list page, a few at a time:
// resolvers reach the database, catalog and the comment service.
func (s *Service) previews(ctx context.Context, items []trustclient.ReviewItem) []*ReviewPreview {
	reads := make([]resolved, len(items))
	var wg sync.WaitGroup
	sem := make(chan struct{}, previewConcurrency)
	for i, it := range items {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer func() { <-sem; wg.Done() }()
			reads[i] = s.resolve(ctx, it.SubjectKind, it.SubjectID)
		}()
	}
	wg.Wait()

	authors := make([]int, len(items))
	var ids []int
	for i, it := range items {
		authors[i] = subjectAuthor(reads[i], it)
		if authors[i] > 0 {
			ids = append(ids, authors[i])
		}
	}
	users, err := s.users.Users(ctx, ids)
	if err != nil {
		slog.Warn("trust v1: review preview authors not read", "error", err)
	}
	out := make([]*ReviewPreview, len(items))
	for i := range items {
		out[i] = s.preview(reads[i], authors[i], users, err == nil)
	}
	return out
}

// subjectAuthor is who wrote the content as the forum reads it, else as the
// trust service recorded it.
func subjectAuthor(r resolved, it trustclient.ReviewItem) int {
	if r.readable && !r.gone && r.sub.AuthorID > 0 {
		return r.sub.AuthorID
	}
	if it.SubjectAuthorID != nil {
		return int(*it.SubjectAuthorID)
	}
	return 0
}

func (s *Service) reportedAuthor(ctx context.Context, kind, rawID string) int {
	r := s.resolve(ctx, kind, rawID)
	if !r.readable || r.gone {
		return 0
	}
	return max(r.sub.AuthorID, 0)
}

func (s *Service) author(ctx context.Context, authorID int, item trustclient.ReviewItem) *ReviewAuthor {
	if authorID < 1 || s.profiles == nil {
		return nil
	}
	profile, active, err := s.profiles.ModerationProfile(ctx, authorID)
	if err != nil {
		slog.Warn("trust v1: review subject author not read", "item", item.ID, "author_id", authorID, "error", err)
		return nil
	}
	if profile == nil {
		return nil
	}
	out := &ReviewAuthor{Object: "review_author", IsAccountActive: active, Profile: *profile}
	out.PastActionedCount = s.pastDecided(ctx, authorID, item, 2)
	out.PastDismissedCount = s.pastDecided(ctx, authorID, item, 3)
	return out
}

// pastDecided counts the author's other items the trust service closed with
// status; the upstream count includes the item under review once it is decided.
func (s *Service) pastDecided(ctx context.Context, authorID int, item trustclient.ReviewItem, status int16) *int {
	page, err := s.trust.ListReviewItems(ctx, httpapi.AccessToken(ctx), trustclient.ReviewQuery{
		Site: s.site, Status: &status, SubjectAuthorID: int64(authorID), Page: 1, Limit: 1,
	})
	if err != nil {
		slog.Warn("trust v1: author history not read", "item", item.ID, "author_id", authorID, "error", err)
		return nil
	}
	n := int(page.Total)
	if item.Status == status && item.SubjectAuthorID != nil && *item.SubjectAuthorID == int64(authorID) {
		n--
	}
	n = max(n, 0)
	return &n
}

func nonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
