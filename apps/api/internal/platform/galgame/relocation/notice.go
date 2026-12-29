package relocation

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"kun-galgame-api/internal/infrastructure/database"
	"kun-galgame-api/internal/infrastructure/markdown"
	msgModel "kun-galgame-api/internal/platform/message/model"
	"kun-galgame-api/internal/platform/message/notifytype"
	topicModel "kun-galgame-api/internal/platform/topic/model"
	topicRepo "kun-galgame-api/internal/platform/topic/repository"
)

const (
	letmoeOrigin = "https://www.letmoe.com"
	// message.content is varchar(233), and the longest sentence around the name
	// runs to 184 runes.
	noticeNameLimit = 40

	announcementCategory = "others"
	announcementSection  = "site"
)

var ErrAnnounced = errors.New("relocation: this author already has a topic with that title")

type Recipient struct {
	ResourceID        int   `gorm:"column:resource_id"`
	WorkID            int   `gorm:"column:work_id"`
	DestinationID     int64 `gorm:"column:destination_id"`
	DestinationPublic bool  `gorm:"column:destination_public"`
	ReceiverID        int   `gorm:"column:receiver_id"`
	Liked             bool  `gorm:"column:liked"`
}

// LetMoe shows a held-back resource (its link was reported dead here) to its
// uploader alone; everyone else gets a 404 there, so they are sent to the game.
func (m Recipient) URL() string {
	if m.DestinationPublic || !m.Liked {
		return letmoeOrigin + "/resource/" + strconv.FormatInt(m.DestinationID, 10)
	}
	return letmoeOrigin + "/game/" + strconv.Itoa(m.WorkID)
}

// Path is the resource's old page: it answers with a redirect to URL, so the
// notification opens the new address and stays an in-site path.
func (m Recipient) Path() string {
	return "/galgame/resource/" + strconv.Itoa(m.ResourceID)
}

func (s *Store) Recipients() ([]Recipient, error) {
	var rows []Recipient
	err := s.db.Raw(`SELECT m.resource_id, m.work_id, m.destination_id, m.destination_public,
			m.uploader_id AS receiver_id, false AS liked
		FROM galgame_resource_relocation m
		WHERE m.retired_at IS NOT NULL AND m.destination_id IS NOT NULL
		UNION
		SELECT m.resource_id, m.work_id, m.destination_id, m.destination_public,
			(k->>'user_id')::int, true
		FROM galgame_resource_relocation m, jsonb_array_elements(m.payload->'likes') k
		WHERE m.retired_at IS NOT NULL AND m.destination_id IS NOT NULL
		  AND (k->>'user_id')::int <> m.uploader_id
		ORDER BY resource_id, liked, receiver_id`).Scan(&rows).Error
	return rows, err
}

const noticeReason = "鲲 Galgame 论坛今后只负责 Galgame，3D SLG 等同人游戏的资源改由 一起萌·LetMoe（letmoe.com）负责。"

func Notice(workName string, m Recipient) string {
	name := []rune(strings.TrimSpace(workName))
	if len(name) > noticeNameLimit {
		name = append(name[:noticeNameLimit-1], '…')
	}
	subject := fmt.Sprintf("您发布的《%s》资源", string(name))
	if m.Liked {
		subject = fmt.Sprintf("您点赞过的《%s》资源", string(name))
	}
	var where string
	switch {
	case m.DestinationPublic && m.Liked:
		where = "新地址：" + m.URL() + " ，您的点赞已转为那边的收藏。"
	case m.DestinationPublic:
		where = "新地址：" + m.URL() + " 。"
	case m.Liked:
		where = "它的链接此前被报告失效，发布者修复并通过审核后会重新公开，游戏页：" + m.URL() + " 。"
	default:
		where = "它的链接此前被报告失效，请登录 LetMoe 打开 " + m.URL() + " 修改链接，保存后重新送审，通过后公开。"
	}
	return subject + "已搬迁到 一起萌·LetMoe，" + where + noticeReason
}

// Notify reports whether the notification was new.
func (s *Store) Notify(senderID int, m Recipient, content string) (bool, error) {
	return s.notifyOnce(senderID, m.ReceiverID, m.Path(), msgModel.ResourceRef(m.ResourceID, m.WorkID), content)
}

func (s *Store) notifyOnce(senderID, receiverID int, link string, ref msgModel.Ref, content string) (bool, error) {
	if receiverID <= 0 || receiverID == senderID {
		return false, nil
	}
	kind := notifytype.ToDB(notifytype.ResourceRelocated)
	var existing int64
	err := s.db.Model(&msgModel.Message{}).
		Where("receiver_id = ? AND type = ? AND link = ?", receiverID, kind, link).
		Count(&existing).Error
	if err != nil || existing > 0 {
		return false, err
	}
	return true, s.db.Create(&msgModel.Message{
		SenderID:   senderID,
		ReceiverID: receiverID,
		Type:       kind,
		Content:    content,
		Link:       link,
		Ref:        ref,
	}).Error
}

type Summary struct {
	ReceiverID int `gorm:"column:receiver_id"`
	Uploaded   int `gorm:"column:uploaded"`
	Works      int `gorm:"column:works"`
	HeldBack   int `gorm:"column:held_back"`
	Liked      int `gorm:"column:liked"`
}

func (s *Store) Summaries(since time.Time) ([]Summary, error) {
	var rows []Summary
	err := s.db.Raw(`WITH moved AS (
			SELECT m.work_id, m.uploader_id, m.destination_public, m.payload
			FROM galgame_resource_relocation m
			WHERE m.retired_at >= ? AND m.destination_id IS NOT NULL
		), shares AS (
			SELECT uploader_id AS receiver_id, work_id, true AS uploaded, NOT destination_public AS held_back FROM moved
			UNION ALL
			SELECT (k->>'user_id')::int, work_id, false, false
			FROM moved, jsonb_array_elements(moved.payload->'likes') k
			WHERE (k->>'user_id')::int <> moved.uploader_id
		)
		SELECT receiver_id,
			COUNT(*) FILTER (WHERE uploaded) AS uploaded,
			COUNT(DISTINCT work_id) FILTER (WHERE uploaded) AS works,
			COUNT(*) FILTER (WHERE held_back) AS held_back,
			COUNT(*) FILTER (WHERE NOT uploaded) AS liked
		FROM shares GROUP BY receiver_id ORDER BY receiver_id`, since).Scan(&rows).Error
	return rows, err
}

func SummaryNotice(m Summary) string {
	var b strings.Builder
	if m.Uploaded > 0 {
		fmt.Fprintf(&b, "您发布的 %d 条资源（%d 部作品）已搬迁到 一起萌·LetMoe（letmoe.com），用同一个账号登录即可继续管理，本站的旧资源链接会自动跳转到新地址。", m.Uploaded, m.Works)
		if m.HeldBack > 0 {
			fmt.Fprintf(&b, "其中 %d 条的链接此前被报告失效，请在 LetMoe 修改链接后重新送审。", m.HeldBack)
		}
	}
	switch {
	case m.Liked > 0 && m.Uploaded > 0:
		fmt.Fprintf(&b, "您点赞过的 %d 条资源也已搬迁，点赞已转为 LetMoe 上的收藏。", m.Liked)
	case m.Liked > 0:
		fmt.Fprintf(&b, "您点赞过的 %d 条资源已搬迁到 一起萌·LetMoe（letmoe.com），点赞已转为那边的收藏。", m.Liked)
	}
	return b.String() + noticeReason
}

func (s *Store) NotifySummary(senderID, topicID int, m Summary) (bool, error) {
	return s.notifyOnce(senderID, m.ReceiverID, "/topic/"+strconv.Itoa(topicID), msgModel.TopicRef(topicID), SummaryNotice(m))
}

// Announce posts the announcement as an ordinary topic of authorID. It goes
// around createTopic on purpose: that path spends the author's daily quota and
// pays a publish reward, and neither belongs to an operator's notice.
func (s *Store) Announce(ctx context.Context, authorID int, title, body string) (int, error) {
	title = strings.TrimSpace(title)
	body = markdown.NormalizeStoredContent(strings.TrimSpace(body))
	if title == "" || body == "" {
		return 0, errors.New("relocation: the announcement needs a title and a body")
	}
	topic := topicModel.Topic{
		AccessScope: "public",
		Title:       title,
		Content:     body,
		Category:    announcementCategory,
		UserID:      authorID,
		CoverImages: topicModel.ImageTokens{},
	}
	err := topicRepo.NewTopicRepository(database.PoolOf(s.db)).InTx(ctx, func(tx *topicRepo.Tx) error {
		existing, err := tx.HasTopicTitled(ctx, authorID, title)
		if err != nil {
			return err
		}
		if existing {
			return ErrAnnounced
		}
		if err := tx.CreateTopic(ctx, &topic); err != nil {
			return err
		}
		rules, err := tx.FindSectionRules(ctx, []string{announcementSection})
		if err != nil {
			return err
		}
		section, ok := rules[announcementSection]
		if !ok {
			return fmt.Errorf("topic section %q is missing", announcementSection)
		}
		if err := tx.ReplaceSectionRelations(ctx, topic.ID, []int{section.ID}); err != nil {
			return err
		}
		return tx.WatchOwnTopic(ctx, authorID, topic.ID)
	})
	if err != nil {
		return 0, err
	}
	return topic.ID, nil
}
