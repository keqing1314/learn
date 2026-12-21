package user

import "time"

type User struct {
	UserBase
	Birthday time.Time `json:"Birthday"`
}

type UserVo struct {
	UserBase
	Birthday string `json:"Birthday"`
}

type UserBase struct {
	Username string `json:"username"`
	Addr     string `json:"address"`
	Email    string `json:"email"`
}
