package querys

import "github.com/google/uuid"

type Auth struct {
	Id   uuid.UUID `db:"id"`
	Role string    `db:"role"`

	Login    string `db:"login"`
	Password string `db:"password_hash"`
}

type PasswordChange struct {
	Name     string `db:"name"`
	Surname  string `db:"surname"`
	Email    string `db:"email"`
	Login    string `db:"login"`
	Password string `db:"password_hash"`
}
