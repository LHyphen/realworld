package model

type User struct {
	Email    string `xorm:"email"`
	Username string `xorm:"username"`
	Bio      string `xorm:"bio"`
	Image    string `xorm:"image"`
}
