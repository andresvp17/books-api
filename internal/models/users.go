package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailDuplicated    = errors.New("a user with that email already exists")
	ErrUsernameDuplicated = errors.New("a user with that username already exists")
)

type Password struct {
	Hash []byte
}

type User struct {
	ID        uuid.UUID `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Password  Password  `json:"password"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Role      RoleField `json:"role"`
}

func (p *Password) Set(text string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(text), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	//p.text = &text
	p.Hash = hash

	return nil
}

func (p *Password) Matches(text string) bool {
	err := bcrypt.CompareHashAndPassword(p.Hash, []byte(text))
	return err == nil
}
