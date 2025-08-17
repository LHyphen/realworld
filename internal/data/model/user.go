package model

type User struct {
	ID       int64
	Email    string `xorm:"email"`
	Username string `xorm:"username"`
	Password string `xorm:"password"`
	Bio      string `xorm:"bio"`
	Image    string `xorm:"image"`
}
