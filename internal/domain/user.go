package domain

type TgUser struct {
	ID           int64
	IsRegistered bool
}

type RegisteredUser struct {
	ID       int64
	Username string
	FullName string
	Phone    string
	Email    string
}

type TgUserModel struct {
	ID           int64
	IsRegistered bool
}

type RegisteredUserModel struct {
	ID       int64
	Username string
	FullName string
	Phone    string
	Email    string
}
