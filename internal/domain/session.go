package domain

type RegState string

const (
	StateRegFullName RegState = "reg_full_name"
	StateRegPhone    RegState = "reg_phone"
	StateRegEmail    RegState = "reg_email"
)

type RegSession struct {
	State    RegState
	Username string
	FullName string
	Phone    string
	Email    string
}

type RegSessionModel struct {
	State    RegState
	Username string
	FullName string
	Phone    string
	Email    string
}
