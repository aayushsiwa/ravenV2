package models

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type SignupPayload struct {
	Username        string                 `json:"username" binding:"required,username"`
	Password        string                 `json:"password" binding:"required,password"`
	ConfirmPassword string                 `json:"confirmPassword" binding:"required,eqfield=Password"`
	Choices         []FeedPreferenceChoice `json:"choices" binding:"required,min=1"`
}

type LoginPayload struct {
	Username string `json:"username" binding:"required,username"`
	Password string `json:"password" binding:"required,password,min=8,max=128"`
}

type UserClaims struct {
	UserID   string `json:"userID"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

type GenerateTokenRequest struct {
	UserID                 string        `json:"userID"`
	Username               string        `json:"username"`
	AccessTokenTTLSeconds  time.Duration `json:"accessTokenTTLSeconds"`
	RefreshTokenTTLSeconds time.Duration `json:"refreshTokenTTLSeconds"`
}

type GenerateTokenResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	ExpiresIn    int64  `json:"expiresIn"`
}

type ValidateTokenRequest struct {
	Token string `json:"token"`
}

type ValidateTokenResponse struct {
	IsValid  bool   `json:"isValid"`
	Username string `json:"username"`
	UserID   string `json:"userId"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refreshToken"`
}
