package models

type FeedChoice struct {
	Provider string `json:"provider"`
	Category string `json:"category"`
	Topic    string `json:"topic"`
}
