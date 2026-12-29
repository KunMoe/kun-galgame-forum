package ratingapiv1

import (
	"strings"
	"testing"

	"kun-galgame-api/internal/platform/moemoepoint"
)

func TestRatingRewardMeasuresTheTextNotTheMarkup(t *testing.T) {
	word := strings.Repeat("a", moemoepoint.RatingLenThresholdMedium-1)
	if got := ratingReward("**" + word + "**"); got != moemoepoint.RatingRewardLow {
		t.Errorf("markup counted toward the reward: got %d", got)
	}
	if got := ratingReward("||" + word + "a||"); got != moemoepoint.RatingRewardMedium {
		t.Errorf("a spoiler's text must count: got %d", got)
	}
}
