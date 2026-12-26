package annualrecap

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"time"
)

// Growth is one kind of content: what was added per month, and how many there
// are in all. LastYear is null for a kind that was not there all of last year.
type Growth struct {
	Metric   string   `json:"metric"`
	ThisYear [12]int  `json:"this_year"`
	LastYear *[12]int `json:"last_year"`
	Total    int      `json:"total"`
}

// Metrics is every kind of growth, in the order the recap shows them.
var Metrics = []string{"user", "topic", "reply", "comment", "work", "resource", "rating"}

type Repository struct {
	Owner       string `json:"owner"`
	Name        string `json:"name"`
	StarCount   int    `json:"star_count"`
	CommitCount int    `json:"commit_count"`
}

// Site is annual_recap_site.data.
type Site struct {
	Growth          []Growth     `json:"growth"`
	RepositoryCount int          `json:"repository_count"`
	StarCount       int          `json:"star_count"`
	CommitCount     int          `json:"commit_count"`
	Repositories    []Repository `json:"repositories"`
	CountedAt       time.Time    `json:"-"`
}

const shownRepositories = 10

func eachLine(r io.Reader, read func(line []byte) error) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(nil, 1<<20)
	for n := 1; sc.Scan(); n++ {
		if len(sc.Bytes()) == 0 {
			continue
		}
		if err := read(sc.Bytes()); err != nil {
			return fmt.Errorf("line %d: %w", n, err)
		}
	}
	return sc.Err()
}

// ReadGrowth adds one export. Comments live in two databases, so a metric read
// twice is summed.
func (s *Site) ReadGrowth(r io.Reader) error {
	return eachLine(r, func(line []byte) error {
		var g Growth
		if err := json.Unmarshal(line, &g); err != nil {
			return err
		}
		for i := range s.Growth {
			if have := &s.Growth[i]; have.Metric == g.Metric {
				have.Total += g.Total
				for m := range g.ThisYear {
					have.ThisYear[m] += g.ThisYear[m]
					if have.LastYear != nil && g.LastYear != nil {
						have.LastYear[m] += g.LastYear[m]
					}
				}
				return nil
			}
		}
		s.Growth = append(s.Growth, g)
		return nil
	})
}

// ReadRepositories counts every repository and keeps the top ones by stars plus
// this year's commits.
func (s *Site) ReadRepositories(r io.Reader) error {
	var all []Repository
	if err := eachLine(r, func(line []byte) error {
		var repo Repository
		if err := json.Unmarshal(line, &repo); err != nil {
			return err
		}
		all = append(all, repo)
		return nil
	}); err != nil {
		return err
	}
	sort.SliceStable(all, func(i, j int) bool {
		return all[i].StarCount+all[i].CommitCount > all[j].StarCount+all[j].CommitCount
	})
	s.RepositoryCount, s.StarCount, s.CommitCount = len(all), 0, 0
	for _, repo := range all {
		s.StarCount += repo.StarCount
		s.CommitCount += repo.CommitCount
	}
	s.Repositories = all[:min(len(all), shownRepositories)]
	return nil
}
