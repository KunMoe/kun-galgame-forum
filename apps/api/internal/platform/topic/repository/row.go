package repository

import "strings"

// SortBy is the value a keyset list carries beside each row; one of the two.
type SortBy struct {
	Int  string
	Time string
}

// RowColumns selects a TopicKeysetRow from topic under this alias.
func RowColumns(alias string, by SortBy) string {
	names := []string{
		"id", "title", "view", "status", "is_nsfw", "like_count", "reply_count", "comment_count", "best_answer_id",
		"status_update_time", "created", "upvote_time", "edited", "cover_images", "user_id", "category",
		"favorite_count", "upvote_count", "ai_summary",
	}
	for i, n := range names {
		names[i] = alias + "." + n
	}
	if by.Int == "" {
		by.Int = "0"
	}
	if by.Time == "" {
		by.Time = "'epoch'::timestamptz"
	}
	return strings.Join(names, ", ") + ", (" + by.Int + ")::bigint AS sort_int, " + by.Time + " AS sort_time"
}
