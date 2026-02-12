package models

import (
	"errors"
	"time"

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
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Password  Password  `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	IsActive  bool      `json:"is_active"`
	RoleID    int64     `json:"role_id"`
	Role      string    `json:"role"`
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
