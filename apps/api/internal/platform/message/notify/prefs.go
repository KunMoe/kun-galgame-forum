package notify

import "strings"

const KeyChat = "chat"

var LocalNotificationTypes = []string{
	string(Upvoted), string(Liked), string(Favorite),
	string(Replied), string(Commented), string(Mentioned),
	string(Followed),
	string(Solution), string(PinReply), string(Expired),
	string(Requested), string(Merged), string(Declined),
	string(LotteryWon), string(LotteryClosed),
	string(LotteryExpired), string(LotteryReturned), string(PollClosed),
	string(PollOptionGone),
	"quiz-answered",
	string(UserFollowed), string(FolloweeTopic), string(FolloweeActivity),
	string(SubscribedTopic),
	string(ResourceRelocated),
	string(ResourceRemoved),
	string(SystemNotice),
}

func SplitMuted(muted []string) (local []string, chatMuted bool) {
	for _, k := range muted {
		switch {
		case k == KeyChat:
			chatMuted = true
		case strings.HasPrefix(k, "wiki:"):
		default:
			local = append(local, k)
		}
	}
	return local, chatMuted
}
