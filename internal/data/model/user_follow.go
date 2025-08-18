package model

type UserFollow struct {
	ID         int64
	UserId     int64 `xorm:"user_id"`
	FollowerId int64 `xorm:"follower_id"`
}
