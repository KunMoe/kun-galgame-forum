// Package model is what a search asks for.
package model

type Query struct {
	Keywords      []string
	Offset        int
	Limit         int
	Authenticated bool
	IncludeNSFW   bool
	Section       string
	Order         TopicOrder
}

type TopicOrder string

const (
	OrderRelevance TopicOrder = ""
	OrderNewest    TopicOrder = "newest"
	OrderActive    TopicOrder = "active"
	OrderViews     TopicOrder = "views"
	OrderLikes     TopicOrder = "likes"
)
