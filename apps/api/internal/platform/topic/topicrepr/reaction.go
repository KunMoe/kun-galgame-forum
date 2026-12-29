package topicrepr

import (
	"kun-galgame-api/internal/infrastructure/httpapi/repr"

	"github.com/danielgtaylor/huma/v2"
)

type ReactionToken string

func (ReactionToken) Schema(huma.Registry) *huma.Schema {
	s := repr.OpenEnum("reaction", 16)
	s.Pattern = "^[a-z][a-z0-9_]*$"
	s.Description = "Reaction token, such as like, dislike, heart or clap. The vocabulary grows; show an unknown token with a neutral fallback."
	return s
}

type ReactionSummary struct {
	Reaction ReactionToken   `json:"reaction" doc:"Reaction token, such as like, dislike, heart or clap. The vocabulary grows; show an unknown token with a neutral fallback."`
	Count    int             `json:"count" minimum:"1" doc:"Number of reactions with this token."`
	Reactors []repr.UserRef  `json:"reactors" maxItems:"3" doc:"Up to three of the earliest reactors, oldest first. Banned users are left out, so it can hold fewer than min(count, 3). Empty array if none remain."`
	Viewer   *ReactionViewer `json:"viewer" doc:"The caller's own state on this reaction. null for an anonymous caller."`
}

type ReactionViewer struct {
	HasReacted bool `json:"has_reacted" doc:"Whether the caller reacted with this token."`
}

var ReactionVocabulary = []string{
	"like", "dislike",
	"heart", "fire", "party", "love",
	"clap", "thinking", "mindblown", "scream",
	"cry", "pray", "eyes", "hundred",
	"partyface", "starstruck",
	"angry", "anxious", "banana", "eyebrow",
	"voltage", "hotdog", "hot", "sob",
	"moai", "newmoon", "police", "pouting",
	"salute", "shrimp", "halo", "sunglasses",
	"whale",
}
