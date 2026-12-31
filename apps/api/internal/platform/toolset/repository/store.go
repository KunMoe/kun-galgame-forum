package repository

import (
	"context"
	"errors"
	"math"
	"strings"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/toolset/model"
	"kun-galgame-api/internal/platform/toolset/repository/sqlcgen"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("toolset: row not found")

type Store struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, q: sqlcgen.New(pool)}
}

func (s *Store) Ready() bool {
	return s != nil && s.pool != nil
}

func notFound(err error) error {
	if database.NoRows(err) {
		return ErrNotFound
	}
	return err
}

// touched turns "no row" into ErrNotFound for a write that names one.
func touched(n int64, err error) error {
	if err == nil && n == 0 {
		return ErrNotFound
	}
	return err
}

func one[T any](row T, err error) (*T, error) {
	if err != nil {
		return nil, notFound(err)
	}
	return &row, nil
}

func (s *Store) inTx(ctx context.Context, fn func(*sqlcgen.Queries, pgx.Tx) error) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error { return fn(s.q.WithTx(tx), tx) })
}

func (s *Store) Find(ctx context.Context, id int) (*model.GalgameToolset, error) {
	return one(s.q.GetToolset(ctx, id))
}

func (s *Store) IncrementView(ctx context.Context, id int) error {
	return touched(s.q.BumpView(ctx, id))
}

func (s *Store) IncrementDownload(ctx context.Context, id int) error {
	return touched(s.q.BumpDownload(ctx, id))
}

func (s *Store) Aliases(ctx context.Context, toolsetIDs []int) (map[int][]string, error) {
	out := map[int][]string{}
	if len(toolsetIDs) == 0 {
		return out, nil
	}
	rows, err := s.q.ListAliases(ctx, toolsetIDs)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.ToolsetID] = append(out[r.ToolsetID], r.Name)
	}
	return out, nil
}

type PracticalityAgg struct {
	Average      *float64
	Count        int
	Distribution [5]int
}

func (s *Store) Practicality(ctx context.Context, toolsetIDs []int) (map[int]PracticalityAgg, error) {
	out := map[int]PracticalityAgg{}
	if len(toolsetIDs) == 0 {
		return out, nil
	}
	rows, err := s.q.CountRates(ctx, toolsetIDs)
	if err != nil {
		return nil, err
	}
	sums := map[int]int{}
	for _, r := range rows {
		agg := out[r.ToolsetID]
		agg.Count += r.N
		if r.Rate >= 1 && r.Rate <= 5 {
			agg.Distribution[r.Rate-1] = r.N
		}
		sums[r.ToolsetID] += r.Rate * r.N
		out[r.ToolsetID] = agg
	}
	for id, agg := range out {
		if agg.Count > 0 {
			rounded := math.Round(float64(sums[id])/float64(agg.Count)*100) / 100
			agg.Average = &rounded
			out[id] = agg
		}
	}
	return out, nil
}

func (s *Store) UserRating(ctx context.Context, toolsetID, userID int) (*int, error) {
	rate, err := s.q.GetUserRate(ctx, sqlcgen.GetUserRateParams{ToolsetID: toolsetID, UserID: userID})
	if database.NoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rate, nil
}

func (s *Store) UpsertPracticality(ctx context.Context, toolsetID, userID, rate int) error {
	return s.q.PutRate(ctx, sqlcgen.PutRateParams{Rate: rate, UserID: userID, ToolsetID: toolsetID})
}

func (s *Store) DownloadSums(ctx context.Context, toolsetIDs []int) (map[int]int, error) {
	out := map[int]int{}
	if len(toolsetIDs) == 0 {
		return out, nil
	}
	rows, err := s.q.SumDownloads(ctx, toolsetIDs)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.ToolsetID] = r.Total
	}
	return out, nil
}

func (s *Store) ContributorIDs(ctx context.Context, toolsetID int) ([]int, error) {
	return s.q.ListContributorIDs(ctx, toolsetID)
}

func (s *Store) Resources(ctx context.Context, toolsetID int) ([]model.GalgameToolsetResource, error) {
	return s.q.ListResources(ctx, toolsetID)
}

func (s *Store) FileResources(ctx context.Context, toolsetID int) ([]model.GalgameToolsetResource, error) {
	return s.q.ListFileResources(ctx, toolsetID)
}

func (s *Store) FindResource(ctx context.Context, id int) (*model.GalgameToolsetResource, error) {
	return one(s.q.GetResource(ctx, id))
}

func (s *Store) UploadsByUUIDs(ctx context.Context, uuids []string) (map[string]model.ToolsetUpload, error) {
	out := map[string]model.ToolsetUpload{}
	if len(uuids) == 0 {
		return out, nil
	}
	rows, err := s.q.ListUploads(ctx, uuids)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.ArtifactUUID] = r
	}
	return out, nil
}

// CreateToolset fills row with what was stored.
func (s *Store) CreateToolset(ctx context.Context, row *model.GalgameToolset, aliases []string) error {
	return s.inTx(ctx, func(q *sqlcgen.Queries, _ pgx.Tx) error {
		stored, err := q.CreateToolset(ctx, sqlcgen.CreateToolsetParams{
			Name: row.Name, Description: row.Description, Type: row.Type, Language: row.Language,
			Platform: row.Platform, Homepage: row.Homepage, Version: row.Version, UserID: row.UserID,
		})
		if err != nil {
			return err
		}
		*row = stored
		if err := replaceAliases(ctx, q, row.ID, aliases); err != nil {
			return err
		}
		return q.AddContributor(ctx, sqlcgen.AddContributorParams{ToolsetID: row.ID, UserID: row.UserID})
	})
}

func (s *Store) PatchToolset(ctx context.Context, id int, fields map[string]any, aliases []string) error {
	return s.inTx(ctx, func(q *sqlcgen.Queries, tx pgx.Tx) error {
		if len(fields) > 0 {
			if err := touched(database.UpdateColumns(ctx, tx, `galgame_toolset`, id, fields)); err != nil {
				return err
			}
		}
		if aliases != nil {
			return replaceAliases(ctx, q, id, aliases)
		}
		return nil
	})
}

func (s *Store) DeleteToolset(ctx context.Context, id int) error {
	return s.inTx(ctx, func(q *sqlcgen.Queries, _ pgx.Tx) error {
		for _, step := range []func(context.Context, int) error{
			q.DeleteAliases, q.DeleteContributors, q.DeleteRates, q.DeleteResources, q.DeleteUploads,
		} {
			if err := step(ctx, id); err != nil {
				return err
			}
		}
		return touched(q.DeleteToolset(ctx, id))
	})
}

func replaceAliases(ctx context.Context, q *sqlcgen.Queries, toolsetID int, aliases []string) error {
	if err := q.DeleteAliases(ctx, toolsetID); err != nil {
		return err
	}
	for _, name := range aliases {
		if err := q.AddAlias(ctx, sqlcgen.AddAliasParams{Name: name, ToolsetID: toolsetID}); err != nil {
			return err
		}
	}
	return nil
}

// CreateResource fills row with what was stored.
func (s *Store) CreateResource(ctx context.Context, row *model.GalgameToolsetResource) error {
	return s.inTx(ctx, func(q *sqlcgen.Queries, _ pgx.Tx) error {
		stored, err := q.CreateResource(ctx, sqlcgen.CreateResourceParams{
			Content: row.Content, Type: row.Type, ArtifactUUID: row.ArtifactUUID, Code: row.Code,
			Password: row.Password, Size: row.Size, Note: row.Note, ToolsetID: row.ToolsetID, UserID: row.UserID,
		})
		if err != nil {
			return err
		}
		*row = stored
		if err := q.AddContributor(ctx, sqlcgen.AddContributorParams{ToolsetID: row.ToolsetID, UserID: row.UserID}); err != nil {
			return err
		}
		return q.TouchResourceTime(ctx, row.ToolsetID)
	})
}

func (s *Store) PatchResource(ctx context.Context, id int, fields map[string]any) error {
	return touched(database.UpdateColumns(ctx, s.pool, `galgame_toolset_resource`, id, fields))
}

func (s *Store) DeleteResource(ctx context.Context, id int) error {
	return touched(s.q.DeleteResource(ctx, id))
}

func (s *Store) InsertUpload(ctx context.Context, row *model.ToolsetUpload) error {
	return s.q.CreateUpload(ctx, sqlcgen.CreateUploadParams{
		ArtifactUUID: row.ArtifactUUID, ToolsetID: row.ToolsetID, UserID: row.UserID,
		Filename: row.Filename, FileSize: row.FileSize,
	})
}

func (s *Store) FindUpload(ctx context.Context, toolsetID int, uuid string) (*model.ToolsetUpload, error) {
	return one(s.q.GetUpload(ctx, sqlcgen.GetUploadParams{ArtifactUUID: uuid, ToolsetID: toolsetID}))
}

func (s *Store) DeleteUpload(ctx context.Context, uuid string) error {
	return touched(s.q.DeleteUpload(ctx, uuid))
}

func (s *Store) CompleteUpload(ctx context.Context, uuid string, userID int, fileSize int64) (first bool, err error) {
	err = s.inTx(ctx, func(q *sqlcgen.Queries, _ pgx.Tx) error {
		n, err := q.CompleteUpload(ctx, uuid)
		if first = n == 1; err != nil || !first {
			return err
		}
		return q.ChargeDailyUpload(ctx, sqlcgen.ChargeDailyUploadParams{FileSize: fileSize, UserID: userID})
	})
	return first, err
}

func (s *Store) DailyUploadState(ctx context.Context, userID int) (bytes int64, moe int, err error) {
	state, err := s.q.GetDailyUpload(ctx, userID)
	if database.NoRows(err) {
		return 0, 0, nil
	}
	return state.DailyToolsetUploadBytes, state.Moemoepoint, err
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
