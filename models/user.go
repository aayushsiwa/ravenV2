package models

import "time"

type User struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	AvatarURL *string   `json:"avatarURL"`
	CreatedAt time.Time `json:"createdAtUTC"`
	Password  *string   `json:"-"`
}
