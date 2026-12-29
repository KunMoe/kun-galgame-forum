package service

import (
	"unicode/utf8"

	"kun-galgame-api/pkg/errors"
)

type OAuthCallbackRequest struct {
	Code         string `json:"code"`
	CodeVerifier string `json:"code_verifier"`
}

func (r OAuthCallbackRequest) Validate() *errors.AppError {
	switch {
	case r.Code == "":
		return errors.ErrValidation("Code 不能为空")
	case utf8.RuneCountInString(r.Code) > 2048:
		return errors.ErrValidation("Code 长度不能大于 2048")
	case r.CodeVerifier == "":
		return errors.ErrValidation("CodeVerifier 不能为空")
	case utf8.RuneCountInString(r.CodeVerifier) > 256:
		return errors.ErrValidation("CodeVerifier 长度不能大于 256")
	}
	return nil
}

type SessionResponse struct {
	Token string       `json:"-"`
	User  *UserProfile `json:"user"`
}

// AdultConfirmed and NSFWDisplay are the account's raw pair, never the folded
// stance: the web folds them itself so one function on each side owns the rule.
type UserProfile struct {
	ID             int      `json:"id"`
	Sub            string   `json:"sub"`
	Name           string   `json:"name"`
	Avatar         string   `json:"avatar"`
	Roles          []string `json:"roles"`
	Moemoepoint    int      `json:"moemoepoint"`
	Bio            string   `json:"bio"`
	AdultConfirmed bool     `json:"adult_confirmed"`
	NSFWDisplay    string   `json:"nsfw_display"`
}
