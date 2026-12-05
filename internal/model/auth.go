package model

import (
	"errors"
	"time"
)

var ErrInvalidToken = errors.New("invalid auth token")

type AuthClaims struct {
	Subject   string
	Scopes    []string
	ExpiresAt time.Time
}
