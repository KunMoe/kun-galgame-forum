package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/annualrecap"
	"kun-galgame-api/pkg/config"
	"kun-galgame-api/pkg/logger"

	"github.com/joho/godotenv"
)

// Writes the year-end recaps. export.sh reads the six databases into one
// directory of JSONL files first, and github.sh adds the repositories; every
// step here can run again.
//
//	count    say who qualifies; writes nothing
//	import   write one recap per user who qualifies and the site's own report,
//	         keeping published links, draws and feedback
//	notify   send each user with a recap one system notice
func main() {
	year := flag.Int("year", 2026, "the year to recap")
	in := flag.String("in", "", "count / import: directory written by export.sh")
	only := flag.String("only", "", "count / import: comma-separated user ids, qualified or not; for a trial run")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "用法: annual-recap [flags] count|import|status|notify")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(context.Background(), flag.Arg(0), *year, *in, *only); err != nil {
		slog.Error("annual-recap 失败", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, step string, year int, in, only string) error {
	switch step {
	case "count", "import":
		users, err := choose(in, only)
		if err != nil || step == "count" {
			return err
		}
		store, err := openStore()
		if err != nil {
			return err
		}
		site, err := readSite(in)
		if err != nil {
			return err
		}
		if err := store.Save(ctx, year, users); err != nil {
			return err
		}
		if err := store.SaveSite(ctx, year, site); err != nil {
			return err
		}
		fmt.Printf("已写入 %d 份 %d 年终总结\n", len(users), year)
		return nil
	case "status":
		store, err := openStore()
		if err != nil {
			return err
		}
		return printStatus(ctx, store, year)
	case "notify":
		store, err := openStore()
		if err != nil {
			return err
		}
		n, err := store.Notify(ctx, year)
		if err == nil {
			fmt.Printf("%d 位用户已有通知\n", n)
		}
		return err
	}
	flag.Usage()
	return errors.New("未知步骤 " + step)
}

func printStatus(ctx context.Context, store *annualrecap.Store, year int) error {
	usage, err := store.Usage(ctx, year)
	if err != nil {
		return err
	}
	site, err := store.Site(ctx, year)
	if err != nil {
		return err
	}
	notices, err := store.NoticeCount(ctx, year)
	if err != nil {
		return err
	}
	fmt.Printf("%d 年：总结 %d 份，站点报告 %t，已通知 %d 位；已打开 %d，已公开 %d，已抽奖 %d（共 %d 萌萌点），反馈 %d 条\n",
		year, usage.RecipientCount, site != nil, notices,
		usage.ViewedCount, usage.PublicCount, usage.DrawnCount, usage.DrawnPoints, usage.FeedbackCount)
	return nil
}

func openStore() (*annualrecap.Store, error) {
	_ = godotenv.Load()
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	logger.Init(cfg.Server.Mode)
	return annualrecap.NewStore(database.MustOpen(context.Background(), cfg.Database)), nil
}

func choose(dir, only string) ([]*annualrecap.Source, error) {
	if dir == "" {
		return nil, errors.New("缺少 -in")
	}
	all := annualrecap.Sources{}
	if err := readFile(dir, "accounts", all.ReadAccounts); err != nil {
		return nil, err
	}
	for _, name := range []string{"forum", "catalog", "community", "moyu", "letmoe"} {
		if err := readFile(dir, name, all.Merge); err != nil {
			return nil, err
		}
	}

	var users []*annualrecap.Source
	if only != "" {
		for raw := range strings.SplitSeq(only, ",") {
			id, err := strconv.Atoi(strings.TrimSpace(raw))
			if err != nil {
				return nil, fmt.Errorf("-only: %w", err)
			}
			u, ok := all[id]
			if !ok {
				return nil, fmt.Errorf("-only: 用户 %d 不在 accounts.jsonl 里", id)
			}
			users = append(users, u)
		}
		fmt.Printf("指定 %d 位用户\n", len(users))
	} else {
		users = annualrecap.Eligible(all)
		fmt.Printf("过了门槛 %d 位，今年有东西可总结的 %d 位\n", len(all), len(users))
	}

	personas := map[annualrecap.Persona]int{}
	scores := make([]int, 0, len(users))
	for _, u := range users {
		snap := u.Snapshot()
		personas[snap.Persona]++
		scores = append(scores, snap.GalgameIndex)
	}
	names := make([]string, 0, len(personas))
	for p, n := range personas {
		names = append(names, fmt.Sprintf("%s=%d", p, n))
	}
	sort.Strings(names)
	fmt.Println("称号分布", strings.Join(names, " "))
	if n := len(scores); n > 0 {
		sort.Ints(scores)
		fmt.Printf("Galgame 指数 最低 %d，中位 %d，前 10%% %d，前 1%% %d，最高 %d\n",
			scores[0], scores[n/2], scores[n*9/10], scores[n*99/100], scores[n-1])
	}
	return users, nil
}

func readSite(dir string) (annualrecap.Site, error) {
	var site annualrecap.Site
	for _, name := range []string{"site_accounts", "site_forum", "site_community"} {
		if err := readFile(dir, name, site.ReadGrowth); err != nil {
			return site, err
		}
	}
	return site, readFile(dir, "github", site.ReadRepositories)
}

func readFile(dir, name string, read func(io.Reader) error) error {
	f, err := os.Open(filepath.Join(dir, name+".jsonl"))
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	if err := read(f); err != nil {
		return fmt.Errorf("%s.jsonl: %w", name, err)
	}
	return nil
}
