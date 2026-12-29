package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/galgame/client"
	"kun-galgame-api/internal/platform/galgame/relocation"
	"kun-galgame-api/internal/platform/galgame/repository"
	"kun-galgame-api/pkg/config"
	"kun-galgame-api/pkg/logger"
	"kun-galgame-api/pkg/userclient"

	"github.com/joho/godotenv"
)

// Moves to LetMoe the resources of works whose original language is neither
// Japanese nor Chinese, and of the works listed in -works-file. Each step is
// safe to run again:
//
//	classify  write the works catalog files as doujin games, with resources here, to -out
//	census    what would move, and how far a previous run got
//	snapshot  record every candidate in galgame_resource_relocation
//	push      send the snapshots to LetMoe's import face and store its receipts
//	verify    compare the stored receipts with LetMoe's own record of the import
//	retire    delete the forum's row of every resource LetMoe confirmed
//	notify    tell each uploader and liker where their resource went; with
//	          -summary-since, one message each for the batch retired since then
//	announce  post the announcement topic, its body read from stdin
//	forget    empty the snapshots of retired resources (links and passwords)
//
// The order is the contract: retire only touches a resource whose receipt is
// stored, and refuses one the uploader changed after the snapshot; notify only
// speaks of a resource that was retired.
func main() {
	exclude := flag.String("exclude-works", "", "逗号分隔的 work id, 这些作品的资源不迁")
	worksFile := flag.String("works-file", "", "census / snapshot: classify 写出的 TSV, 其中的作品也迁 (第一列是 work id)")
	dryRun := flag.Bool("dry-run", false, "push: 只让 LetMoe 校验不写入; retire / notify / forget: 只报告不写入")
	out := flag.String("out", "", "classify: TSV 写到此路径; snapshot: 另存一份 JSONL 到此路径 (含链接与密码, 勿入库)")
	limit := flag.Int("limit", 0, "push: 最多发送多少条, 0 为全部")
	sender := flag.Int("sender", 0, "notify / announce: 以哪个用户 id 的名义发出")
	summarySince := flag.String("summary-since", "", "notify: 改为每人一条汇总, 只算此刻之后下架的资源 (2006-01-02 或 RFC3339, 日期按北京时间)")
	topicID := flag.Int("topic", 0, "notify -summary-since: 本批公告话题的 id, 汇总通知链接到它")
	title := flag.String("title", "", "announce: 话题标题")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "用法: relocate-resources [flags] classify|census|snapshot|push|verify|retire|notify|announce|forget")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	excluded, err := parseIDs(*exclude)
	if err != nil {
		fmt.Fprintln(os.Stderr, "exclude-works:", err)
		os.Exit(2)
	}
	included, err := readWorksFile(*worksFile)
	if err != nil {
		fmt.Fprintln(os.Stderr, "works-file:", err)
		os.Exit(2)
	}
	sel := relocation.Selection{Include: included, Exclude: excluded}

	_ = godotenv.Load()
	cfg, err := config.Load()
	if err != nil {
		slog.Error("加载配置失败", "error", err)
		os.Exit(1)
	}
	logger.Init(cfg.Server.Mode)
	db := database.MustGorm(cfg.Database)
	store := relocation.NewStore(database.PoolOf(db))
	ctx := context.Background()
	gc := client.New(cfg.NextMoeAPI.BaseURL, cfg.NextMoeAPI.APIKey, cfg.NextMoeAPI.ImageCDNBase)

	switch flag.Arg(0) {
	case "classify":
		err = classify(ctx, store, gc, *out)
	case "census":
		if err = settleLanguages(ctx, store, repository.NewWorks(database.PoolOf(db)), gc); err == nil {
			err = census(ctx, store, sel)
		}
	case "snapshot":
		if err = settleLanguages(ctx, store, repository.NewWorks(database.PoolOf(db)), gc); err != nil {
			break
		}
		uc := userclient.New(userclient.Config{
			BaseURL:      cfg.OAuth.ServerURL,
			ClientID:     cfg.OAuth.ClientID,
			ClientSecret: cfg.OAuth.ClientSecret,
		})
		err = snapshot(ctx, store, gc, uc, sel, *out)
	case "push":
		err = push(ctx, store, *dryRun, *limit)
	case "verify":
		err = verify(ctx, store)
	case "retire":
		err = retire(ctx, store, *dryRun)
	case "notify":
		if *summarySince == "" {
			err = notify(ctx, store, gc, *sender, *dryRun)
			break
		}
		var since time.Time
		if since, err = parseSince(*summarySince); err == nil {
			err = notifySummaries(ctx, store, *sender, *topicID, since, *dryRun)
		}
	case "announce":
		err = announce(ctx, store, *sender, *title)
	case "forget":
		var n int64
		if n, err = store.Forget(ctx, *dryRun); err == nil {
			slog.Info("已清空快照", "snapshots", n, "dry_run", *dryRun)
		}
	default:
		flag.Usage()
		os.Exit(2)
	}
	if err != nil {
		slog.Error("relocate-resources 失败", "step", flag.Arg(0), "error", err)
		os.Exit(1)
	}
}

func parseIDs(raw string) ([]int, error) {
	ids := []int{}
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := strconv.Atoi(part)
		if err != nil || id <= 0 {
			return nil, fmt.Errorf("%q is not a work id", part)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// The mirror reaches a hundred works every two minutes, and a work it has not
// reached reads as one that stays: six hours after migration 204 a production
// census saw 129 works while 3,994 works with resources still had no language.
func settleLanguages(ctx context.Context, store *relocation.Store, repo *repository.Works, gc *client.GalgameClient) error {
	unsynced, err := store.UnsyncedWorks(ctx)
	if err != nil || len(unsynced) == 0 {
		return err
	}
	ids := make([]int64, len(unsynced))
	for i, id := range unsynced {
		ids[i] = int64(id)
	}
	rendered, hidden, appErr := gc.MirrorByCatalogIDs(ctx, ids)
	if appErr != nil {
		return fmt.Errorf("catalog: %s", appErr.Message)
	}
	langs := make(map[int]string, len(unsynced))
	for _, id := range unsynced {
		row, ok := rendered[id]
		if !ok {
			row, ok = hidden[id]
		}
		if ok && row.OriginalLanguage != "" {
			langs[id] = row.OriginalLanguage
		}
	}
	written, err := repo.SetOriginalLanguages(ctx, langs)
	if err != nil {
		return err
	}
	slog.Info("已补齐原语言", "unsynced", len(unsynced), "answered", len(langs), "written", written)
	return nil
}

func readWorksFile(path string) ([]int, error) {
	if path == "" {
		return nil, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	ids := []int{}
	for i, line := range strings.Split(string(raw), "\n") {
		first, _, _ := strings.Cut(strings.TrimSpace(line), "\t")
		if first == "" || first == "work_id" || strings.HasPrefix(first, "#") {
			continue
		}
		id, err := strconv.Atoi(first)
		if err != nil || id <= 0 {
			return nil, fmt.Errorf("line %d: %q is not a work id", i+1, first)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

const gateInclude = "names,refs,tags"

// classify asks catalog about every work that has resources here and writes
// out the ones the create gate now refuses as doujin games. Works refused for
// their original language are left out: the snapshot takes those by itself.
func classify(ctx context.Context, store *relocation.Store, gc *client.GalgameClient, out string) error {
	if out == "" {
		return fmt.Errorf("-out is required")
	}
	tallies, err := store.WorksWithResources(ctx)
	if err != nil {
		return err
	}
	ids := make([]int, len(tallies))
	for i, t := range tallies {
		ids[i] = t.WorkID
	}
	rows, appErr := gc.CatalogRowsByWorkIDs(ctx, ids, gateInclude, "all")
	if appErr != nil {
		return fmt.Errorf("catalog: %s", appErr.Message)
	}
	var picked []relocation.WorkTally
	unanswered, resources := 0, 0
	names := map[int]string{}
	for _, t := range tallies {
		row, ok := rows[t.WorkID]
		if !ok {
			unanswered++
			continue
		}
		if !client.IsJaZhOriginal(row.OLang) || row.HostsResources() {
			continue
		}
		picked = append(picked, t)
		resources += t.Resources
		names[t.WorkID], _ = row.Names(ctx)
	}
	slices.SortStableFunc(picked, func(a, b relocation.WorkTally) int { return b.Resources - a.Resources })

	var b strings.Builder
	b.WriteString("work_id\tresources\tuploaders\tlast_upload\tname\n")
	for _, t := range picked {
		name := strings.Join(strings.Fields(names[t.WorkID]), " ")
		fmt.Fprintf(&b, "%d\t%d\t%d\t%s\t%s\n", t.WorkID, t.Resources, t.Uploaders, t.LastUpload, name)
	}
	if err := os.WriteFile(out, []byte(b.String()), 0o644); err != nil {
		return err
	}
	slog.Info("已分类", "works_with_resources", len(tallies), "doujin_works", len(picked),
		"doujin_resources", resources, "catalog_unanswered", unanswered, "path", out)
	return nil
}

func checkIncluded(ctx context.Context, gc *client.GalgameClient, included []int) error {
	if len(included) == 0 {
		return nil
	}
	rows, appErr := gc.CatalogRowsByWorkIDs(ctx, included, gateInclude, "all")
	if appErr != nil {
		return fmt.Errorf("catalog: %s", appErr.Message)
	}
	stale := 0
	for _, id := range included {
		if row, ok := rows[id]; !ok || row.HostsResources() {
			stale++
			slog.Error("清单里的作品 catalog 已不判为同人游戏", "work_id", id, "answered", ok)
		}
	}
	if stale > 0 {
		return fmt.Errorf("%d listed works are no longer doujin games on catalog; classify again or pass them to -exclude-works", stale)
	}
	return nil
}

func census(ctx context.Context, store *relocation.Store, sel relocation.Selection) error {
	c, err := store.Census(ctx, sel)
	if err != nil {
		return err
	}
	slog.Info("迁移普查", "works", c.Works, "resources", c.Resources, "uploaders", c.Uploaders,
		"listed_works", len(sel.Include), "excluded_works", len(sel.Exclude),
		"snapshots", c.Snapshots, "pushed", c.Pushed, "retired", c.Retired)
	return nil
}

// The local column is a cache and the snapshot decides what leaves the forum,
// so every candidate work is asked about on catalog before one row is written.
func snapshot(ctx context.Context, store *relocation.Store, gc *client.GalgameClient, uc *userclient.Client, sel relocation.Selection, out string) error {
	included := slices.DeleteFunc(slices.Clone(sel.Include), func(id int) bool { return slices.Contains(sel.Exclude, id) })
	if err := checkIncluded(ctx, gc, included); err != nil {
		return err
	}
	works, err := store.CandidateWorks(ctx, sel)
	if err != nil {
		return err
	}
	ids := make([]int64, len(works))
	for i, w := range works {
		ids[i] = int64(w.WorkID)
	}
	rendered, hidden, appErr := gc.MirrorByCatalogIDs(ctx, ids)
	if appErr != nil {
		return fmt.Errorf("catalog: %s", appErr.Message)
	}
	disagreed := 0
	for _, w := range works {
		row, ok := rendered[w.WorkID]
		if !ok {
			row, ok = hidden[w.WorkID]
		}
		if !ok || row.OriginalLanguage != w.Language {
			disagreed++
			slog.Error("本地原语言与 catalog 不一致", "work_id", w.WorkID, "local", w.Language, "catalog", row.OriginalLanguage, "answered", ok)
		}
	}
	if disagreed > 0 {
		return fmt.Errorf("%d works disagree with catalog; let the mirror settle or pass them to -exclude-works", disagreed)
	}
	n, err := store.Snapshot(ctx, sel)
	if err != nil {
		return err
	}
	slog.Info("已记录快照", "works", len(works), "written", n)
	if err := dropDeletedLikers(ctx, store, uc); err != nil {
		return err
	}
	if out == "" {
		return nil
	}
	rows, err := store.All(ctx)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(out, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	for _, row := range rows {
		if _, err := w.Write(append(row.Payload, '\n')); err != nil {
			_ = f.Close()
			return err
		}
	}
	if err := w.Flush(); err != nil {
		_ = f.Close()
		return err
	}
	slog.Info("已写出 JSONL", "path", out, "lines", len(rows))
	return f.Close()
}

func dropDeletedLikers(ctx context.Context, store *relocation.Store, uc *userclient.Client) error {
	likers, err := store.UnpushedLikers(ctx)
	if err != nil {
		return err
	}
	users, err := uc.Users(ctx, likers)
	if err != nil {
		return fmt.Errorf("oauth users: %w", err)
	}
	var gone []int
	for _, id := range likers {
		if u, ok := users[id]; !ok || u.AnonymizedAt != nil {
			gone = append(gone, id)
		}
	}
	n, err := store.DropLikes(ctx, gone)
	if err != nil {
		return err
	}
	slog.Info("已剔除已注销账号的点赞", "likers", len(likers), "deleted_accounts", len(gone), "snapshots_changed", n)
	return nil
}

func letmoeFromEnv() (*relocation.LetMoe, error) {
	url, key := config.Env("KUN_LETMOE_IMPORT_URL", ""), config.Env("KUN_LETMOE_IMPORT_KEY", "")
	if url == "" || key == "" {
		return nil, fmt.Errorf("KUN_LETMOE_IMPORT_URL and KUN_LETMOE_IMPORT_KEY must both be set")
	}
	return relocation.NewLetMoe(url, key), nil
}

func verify(ctx context.Context, store *relocation.Store) error {
	letmoe, err := letmoeFromEnv()
	if err != nil {
		return err
	}
	theirs, err := letmoe.Receipts(ctx)
	if err != nil {
		return err
	}
	ours, err := store.Receipts(ctx)
	if err != nil {
		return err
	}
	stored := make(map[int]relocation.Receipt, len(ours))
	for _, r := range ours {
		stored[r.ForumID] = r
	}
	var differing, public int
	for _, t := range theirs {
		o, ok := stored[t.ForumID]
		delete(stored, t.ForumID)
		if t.Public {
			public++
		}
		if !ok || o.ResourceID != t.ResourceID || o.Public != t.Public {
			differing++
			slog.Error("回执与 LetMoe 不一致", "forum_id", t.ForumID, "stored", ok,
				"ours", o.ResourceID, "theirs", t.ResourceID, "ours_public", o.Public, "theirs_public", t.Public)
		}
	}
	for id := range stored {
		differing++
		slog.Error("LetMoe 没有这条回执", "forum_id", id)
	}
	slog.Info("对照完成", "letmoe", len(theirs), "forum", len(ours), "public", public, "held_back", len(theirs)-public, "differing", differing)
	if differing > 0 {
		return fmt.Errorf("%d receipts differ from LetMoe's record", differing)
	}
	return nil
}

func push(ctx context.Context, store *relocation.Store, dryRun bool, limit int) error {
	letmoe, err := letmoeFromEnv()
	if err != nil {
		return err
	}
	// A dry run stores nothing, so it would be handed the same first batch for ever.
	if limit <= 0 {
		limit = 1 << 30
	}
	rows, err := store.Unpushed(ctx, limit)
	if err != nil {
		return err
	}
	var landed, valid, failed int
	for start := 0; start < len(rows); start += relocation.BatchSize {
		batch := rows[start:min(start+relocation.BatchSize, len(rows))]
		items := make([]json.RawMessage, len(batch))
		for i, row := range batch {
			items[i] = row.Payload
		}
		receipts, err := letmoe.Import(ctx, items, dryRun)
		if err != nil {
			return fmt.Errorf("batch at %d: %w", start, err)
		}
		for i, r := range receipts {
			if r.ForumID != batch[i].ResourceID {
				return fmt.Errorf("batch at %d: receipt %d names forum_id %d, sent %d", start, i, r.ForumID, batch[i].ResourceID)
			}
			switch {
			case r.Landed():
				if err := store.SaveReceipt(ctx, r.ForumID, r.ResourceID, r.Public); err != nil {
					return err
				}
				landed++
			case dryRun && r.Result == "valid":
				valid++
			default:
				failed++
				slog.Error("LetMoe 拒收", "forum_id", r.ForumID, "result", r.Result, "error", r.Error)
			}
		}
		slog.Info("批次完成", "from", start, "size", len(batch), "landed", landed, "valid", valid, "failed", failed)
	}
	if failed > 0 {
		return fmt.Errorf("%d resources were refused", failed)
	}
	return nil
}

func retire(ctx context.Context, store *relocation.Store, dryRun bool) error {
	ids, err := store.Retirable(ctx)
	if err != nil {
		return err
	}
	if dryRun {
		slog.Info("可下架", "resources", len(ids))
		return nil
	}
	var retired, changed int
	started := time.Now()
	for _, id := range ids {
		switch err := store.Retire(ctx, id); err {
		case nil:
			retired++
		case relocation.ErrChanged:
			changed++
			slog.Warn("快照之后资源有改动或已不存在, 未下架", "resource_id", id)
		default:
			return fmt.Errorf("resource %d: %w", id, err)
		}
	}
	slog.Info("下架完成", "retired", retired, "changed", changed, "elapsed", time.Since(started).Round(time.Millisecond))
	if changed > 0 {
		return fmt.Errorf("%d resources changed after their snapshot; snapshot and push again", changed)
	}
	return nil
}

func notify(ctx context.Context, store *relocation.Store, gc *client.GalgameClient, sender int, dryRun bool) error {
	if sender <= 0 {
		return fmt.Errorf("-sender is required")
	}
	recipients, err := store.Recipients(ctx)
	if err != nil {
		return err
	}
	workIDs := make([]int, len(recipients))
	for i, r := range recipients {
		workIDs[i] = r.WorkID
	}
	works, appErr := gc.CatalogRowsByWorkIDs(ctx, workIDs, "", "all")
	if appErr != nil {
		return fmt.Errorf("catalog: %s", appErr.Message)
	}
	var sent, unnamed int
	receivers := map[int]struct{}{}
	for _, r := range recipients {
		name := "作品 " + strconv.Itoa(r.WorkID)
		if work, ok := works[r.WorkID]; ok {
			name, _ = work.Names(ctx)
		} else {
			unnamed++
		}
		receivers[r.ReceiverID] = struct{}{}
		if dryRun {
			continue
		}
		created, err := store.Notify(ctx, sender, r, relocation.Notice(name, r))
		if err != nil {
			return fmt.Errorf("resource %d to user %d: %w", r.ResourceID, r.ReceiverID, err)
		}
		if created {
			sent++
		}
	}
	slog.Info("通知完成", "rows", len(recipients), "receivers", len(receivers), "sent", sent, "works_without_name", unnamed, "dry_run", dryRun)
	return nil
}

func parseSince(raw string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t, nil
	}
	return time.ParseInLocation("2006-01-02", raw, time.FixedZone("CST", 8*60*60))
}

func notifySummaries(ctx context.Context, store *relocation.Store, sender, topicID int, since time.Time, dryRun bool) error {
	if sender <= 0 || topicID <= 0 {
		return fmt.Errorf("-sender and -topic are required")
	}
	summaries, err := store.Summaries(ctx, since)
	if err != nil {
		return err
	}
	var sent, uploaded, liked, heldBack int
	for _, m := range summaries {
		uploaded, liked, heldBack = uploaded+m.Uploaded, liked+m.Liked, heldBack+m.HeldBack
		if dryRun {
			continue
		}
		created, err := store.NotifySummary(ctx, sender, topicID, m)
		if err != nil {
			return fmt.Errorf("user %d: %w", m.ReceiverID, err)
		}
		if created {
			sent++
		}
	}
	slog.Info("汇总通知完成", "since", since, "receivers", len(summaries), "uploaded", uploaded,
		"held_back", heldBack, "liked", liked, "sent", sent, "dry_run", dryRun)
	return nil
}

func announce(ctx context.Context, store *relocation.Store, sender int, title string) error {
	if sender <= 0 {
		return fmt.Errorf("-sender is required")
	}
	body, err := io.ReadAll(os.Stdin)
	if err != nil {
		return err
	}
	id, err := store.Announce(ctx, sender, title, string(body))
	if err != nil {
		return err
	}
	slog.Info("公告已发布", "topic_id", id, "path", "/topic/"+strconv.Itoa(id))
	return nil
}
