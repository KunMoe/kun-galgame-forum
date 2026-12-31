// Package setting holds the values admins change at runtime. A key without a
// row reads as its default.
package setting

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/platform/setting/sqlcgen"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	TopicAIClassifyEnabled          = "topic_ai.classify_enabled"
	TopicAISummaryEnabled           = "topic_ai.summary_enabled"
	TopicAIClassifyModel            = "topic_ai.classify_model"
	TopicAISummaryModel             = "topic_ai.summary_model"
	TopicAITimeoutMs                = "topic_ai.timeout_ms"
	TopicSummaryMinLength           = "topic_summary.min_length"
	TopicSummaryRegenerateThreshold = "topic_summary.regenerate_threshold"

	AppMinVersion           = "app.min_version"
	AppLatestVersion        = "app.latest_version"
	AppReleaseNotes         = "app.release_notes"
	AppAndroidDownloadURL   = "app.android_download_url"
	AppIOSDownloadURL       = "app.ios_download_url"
	AppWindowsDownloadURL   = "app.windows_download_url"
	AppLinuxDownloadURL     = "app.linux_download_url"
	AppAndroidPackageURL    = "app.android_package_url"
	AppAndroidPackageSize   = "app.android_package_size"
	AppAndroidPackageSHA256 = "app.android_package_sha256"

	TrustCheckEnabled = "trust.check_enabled"
	TrustScanEnabled  = "trust.scan_enabled"

	NotificationRetentionDays = "notification.retention_days"

	TopicBumpWindowMonths = "topic.bump_window_months"
	QuizBumpWindowDays    = "quiz.bump_window_days"

	DlsiteLinkTemplate = "dlsite.link_template"
	DlsiteCouponURL    = "dlsite.coupon_url"
)

var defaults = map[string]any{
	TopicAIClassifyEnabled:          false,
	TopicAISummaryEnabled:           false,
	TopicAIClassifyModel:            "forum.topic-classify",
	TopicAISummaryModel:             "forum.topic-summary",
	TopicAITimeoutMs:                10000,
	TopicSummaryMinLength:           500,
	TopicSummaryRegenerateThreshold: 300,

	AppMinVersion:           "0.1.0",
	AppLatestVersion:        "0.1.0",
	AppReleaseNotes:         "",
	AppAndroidDownloadURL:   "",
	AppIOSDownloadURL:       "",
	AppWindowsDownloadURL:   "",
	AppLinuxDownloadURL:     "",
	AppAndroidPackageURL:    "",
	AppAndroidPackageSize:   0,
	AppAndroidPackageSHA256: "",

	TrustCheckEnabled: false,
	TrustScanEnabled:  false,

	NotificationRetentionDays: 365,

	TopicBumpWindowMonths: 3,
	QuizBumpWindowDays:    3,

	DlsiteLinkTemplate: "https://dlaf.jp/soft/dlaf/=/t/s/link/work/aid/kungal/locale/zh_CN/id/{workno}.html/?locale=zh_CN",
	DlsiteCouponURL:    "",
}

const (
	ttl         = 30 * time.Second
	loadTimeout = 5 * time.Second
)

type Store struct {
	pool *pgxpool.Pool

	mu       sync.Mutex
	values   map[string]json.RawMessage
	loadedAt time.Time
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) load() map[string]json.RawMessage {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.values != nil && time.Since(s.loadedAt) < ttl {
		return s.values
	}
	s.loadedAt = time.Now()
	if s.pool == nil {
		s.values = map[string]json.RawMessage{}
		return s.values
	}
	ctx, cancel := context.WithTimeout(context.Background(), loadTimeout)
	defer cancel()
	rows, err := sqlcgen.New(s.pool).ListSettings(ctx)
	if err != nil {
		// One failed read used to be cached as "no rows", so for the next 30
		// seconds every switch an admin had turned on read as off.
		slog.Error("site settings not read; keeping the last ones", "error", err)
		return s.values
	}
	s.values = make(map[string]json.RawMessage, len(rows))
	for _, r := range rows {
		s.values[r.Key] = r.Value
	}
	return s.values
}

func get[T any](s *Store, key string) T {
	def, _ := defaults[key].(T)
	if s == nil {
		return def
	}
	raw, ok := s.load()[key]
	if !ok {
		return def
	}
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		return def
	}
	return v
}

func (s *Store) Bool(key string) bool     { return get[bool](s, key) }
func (s *Store) Int(key string) int       { return get[int](s, key) }
func (s *Store) String(key string) string { return get[string](s, key) }

// Set writes the given keys in one transaction. Values are not validated
// here; the API checks them against its schema.
func (s *Store) Set(ctx context.Context, values map[string]any, userID int) error {
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		for key, v := range values {
			raw, err := json.Marshal(v)
			if err != nil {
				return err
			}
			if err := q.PutSetting(ctx, sqlcgen.PutSettingParams{Key: key, Value: raw, UpdatedBy: &userID}); err != nil {
				return err
			}
		}
		return nil
	})
	s.mu.Lock()
	s.values = nil
	s.mu.Unlock()
	return err
}
