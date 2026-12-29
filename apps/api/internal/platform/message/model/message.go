package model

import "time"

type Message struct {
	ID      int
	Content string
	Link    string
	Status  string
	Type    string

	SenderID   int
	ReceiverID int

	Ref
	IsSuppressed bool

	CommunityNotificationID *int64
	CommunitySeq            *int64
	CommunityThreadID       *int64
	CommunityPostNumber     *int
	ItemCount               int
	ActorCount              int

	CreatedAt time.Time
	UpdatedAt time.Time
}

type Ref struct {
	SubjectKind string
	SubjectID   int64
	RootKind    string
	RootID      int64
}

const (
	KindTopic         = "topic"
	KindReply         = "reply"
	KindTopicComment  = "topic_comment"
	KindWork          = "work"
	KindResource      = "resource"
	KindRating        = "rating"
	KindQuiz          = "quiz"
	KindQuizAnswer    = "quiz_answer"
	KindWalkthrough   = "walkthrough"
	KindToolset       = "toolset"
	KindWebsite       = "website"
	KindCollection    = "collection"
	KindLottery       = "lottery"
	KindPoll          = "poll"
	KindPollOption    = "poll_option"
	KindEditProposal  = "edit_proposal"
	KindCommunityPost = "community_post"
	KindUser          = "user"
	KindActivity      = "activity"
	KindNotice        = "notice"
)

func Of(kind string, id int64) Ref {
	return Ref{SubjectKind: kind, SubjectID: id, RootKind: kind, RootID: id}
}

func (r Ref) Under(kind string, id int64) Ref {
	r.RootKind, r.RootID = kind, id
	return r
}

func TopicRef(topicID int) Ref { return Of(KindTopic, int64(topicID)) }

func ReplyRef(replyID, topicID int) Ref {
	return Of(KindReply, int64(replyID)).Under(KindTopic, int64(topicID))
}

func TopicCommentRef(commentID, topicID int) Ref {
	return Of(KindTopicComment, int64(commentID)).Under(KindTopic, int64(topicID))
}

func WorkRef(workID int) Ref { return Of(KindWork, int64(workID)) }

func ResourceRef(resourceID, workID int) Ref {
	return Of(KindResource, int64(resourceID)).Under(KindWork, int64(workID))
}

func RatingRef(ratingID, workID int) Ref {
	return Of(KindRating, int64(ratingID)).Under(KindWork, int64(workID))
}

func QuizAnswerRef(answerID, quizID int) Ref {
	return Of(KindQuizAnswer, int64(answerID)).Under(KindQuiz, int64(quizID))
}

func LotteryRef(lotteryID, topicID int) Ref {
	return Of(KindLottery, int64(lotteryID)).Under(KindTopic, int64(topicID))
}

func PollRef(pollID, topicID int) Ref {
	return Of(KindPoll, int64(pollID)).Under(KindTopic, int64(topicID))
}

func PollOptionRef(optionID, topicID int) Ref {
	return Of(KindPollOption, int64(optionID)).Under(KindTopic, int64(topicID))
}

func CommunityPostRef(postID int64, wall Ref) Ref {
	return Of(KindCommunityPost, postID).Under(wall.SubjectKind, wall.SubjectID)
}

func UserRef(userID int) Ref { return Of(KindUser, int64(userID)) }
