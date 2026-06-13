package utils

import (
	"context"
	"log/slog"
	"raven-backend/models"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(ctx context.Context, req *models.GenerateTokenRequest, jwtSecret string) (*models.GenerateTokenResponse, error) {
	expiration := time.Now().Add(req.AccessTokenTTLSeconds)

	claims := &models.UserClaims{
		UserID:   req.UserID,
		Username: req.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiration),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "raven-backend",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	accessToken, err := token.SignedString(jwtSecret)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to sign token", slog.Any("error", err))
		return nil, err
	}

	refreshClaims := &models.UserClaims{
		UserID:   req.UserID,
		Username: req.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(req.RefreshTokenTTLSeconds)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "unocade-auth",
		},
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)

	refresh, err := refreshToken.SignedString(jwtSecret)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to sign refresh token", slog.Any("error", err))
		return nil, err
	}

	return &models.GenerateTokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refresh,
		ExpiresIn:    int64(req.AccessTokenTTLSeconds.Seconds()),
	}, nil
}

func ValidateToken(ctx context.Context, req *models.ValidateTokenRequest, jwtSecret string) (*models.ValidateTokenResponse, error) {
	claims := &models.UserClaims{}

	token, err := jwt.ParseWithClaims(
		req.Token,
		claims,
		func(t *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		},
	)

	if err != nil || !token.Valid {
		slog.ErrorContext(ctx, "Failed to validate token", slog.Any("error", err))
		return &models.ValidateTokenResponse{IsValid: false}, nil
	}

	return &models.ValidateTokenResponse{
		IsValid:  true,
		UserID:   claims.UserID,
		Username: claims.Username,
	}, nil
}

func RefreshToken(ctx context.Context, req *models.RefreshTokenRequest, jwtSecret string) (*models.GenerateTokenResponse, error) {
	validResp, _ := ValidateToken(ctx, &models.ValidateTokenRequest{Token: req.RefreshToken}, jwtSecret)
	if !validResp.IsValid {
		return nil, nil
	}

	return GenerateToken(ctx, &models.GenerateTokenRequest{
		UserID:   validResp.UserID,
		Username: validResp.Username,
	}, jwtSecret)
}
