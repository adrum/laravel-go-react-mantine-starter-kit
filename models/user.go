package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/mail"
)

type User struct {
	ID                     int64                      `json:"id"`
	Name                   string                     `json:"name"`
	Email                  string                     `json:"email"`
	EmailVerifiedAt        *time.Time                 `json:"email_verified_at"`
	Password               string                     `json:"-"`
	RememberToken          *string                    `json:"-"`
	TwoFactorSecret        *crypt.Encrypted[string]   `json:"-"`
	TwoFactorRecoveryCodes *crypt.Encrypted[[]string] `json:"-"`
	TwoFactorConfirmedAt   *time.Time                 `json:"-"`
	CreatedAt              time.Time                  `json:"created_at"`
	UpdatedAt              time.Time                  `json:"updated_at"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

func (u User) HasEnabledTwoFactor() bool {
	return u.TwoFactorSecret != nil && u.TwoFactorConfirmedAt != nil
}

// PasswordRules is the passwordrules attribute hint that password managers
// read when they generate a new password...
const PasswordRules = "minlength: 8;"
