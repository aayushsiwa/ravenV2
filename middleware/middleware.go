package middleware

import (
	"log/slog"
	"net/http"
	"raven-backend/models"
	"raven-backend/utils"
	"time"

	"github.com/gin-gonic/gin"
)

type AuthMiddleware interface {
	Authenticate(jwtSecret string, isRequired bool) gin.HandlerFunc
}

func Authenticate(jwtSecret string, isRequired bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()

		accessToken, _ := c.Cookie("access_token")
		refreshToken, _ := c.Cookie("refresh_token")

		var validateResp *models.ValidateTokenResponse

		var err error

		// --------------------------------------------------
		// Step 1: Validate access token if present
		// --------------------------------------------------

		if !isRequired {
			c.Next()
			return
		}

		if accessToken != "" {
			// log.Info("User has access token, trying validating")
			validateResp, err = utils.ValidateToken(
				ctx,
				&models.ValidateTokenRequest{Token: accessToken},
				jwtSecret,
			)
			if err != nil || validateResp == nil || !validateResp.IsValid {
				//log.Info("Access token invalid or expired")
				validateResp = nil
			}
		}

		// --------------------------------------------------
		// Step 2: If access token invalid, try refresh token
		// --------------------------------------------------
		if validateResp == nil && refreshToken != "" {
			validateResp, err = utils.ValidateToken(ctx, &models.ValidateTokenRequest{Token: refreshToken}, jwtSecret)
			// validate refresh token
			if err != nil || !validateResp.IsValid || validateResp == nil {
				slog.Info("token validation failed")
				c.JSON(http.StatusUnauthorized, gin.H{
					"error": "invalid or expired refresh token",
				})
				c.Abort()

				return
			}

			// Validate new access token
			refreshResp, err := utils.GenerateToken(
				ctx,
				&models.GenerateTokenRequest{Username: validateResp.Username, UserID: validateResp.UserID},
				jwtSecret,
			)
			if err != nil || refreshResp == nil {
				c.JSON(http.StatusUnauthorized, gin.H{
					"error": "failed to generate new tokens",
				})
				c.Abort()

				return
			}

			// --------------------------------------------------
			// Step 3: Set new cookies
			// --------------------------------------------------
			c.SetCookie(
				"access_token",
				refreshResp.AccessToken,
				int(refreshResp.ExpiresIn),
				"/",
				"",
				false,
				false,
			)

			c.SetCookie(
				"refresh_token",
				refreshResp.RefreshToken,
				int((7 * 24 * time.Hour).Seconds()),
				"/",
				"",
				false,
				true,
			)
		}

		if validateResp == nil {
			slog.Error("token validation failed")
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "no authentication tokens provided or valid",
			})
			c.Abort()

			return
		}

		slog.Info("user authenticated")

		c.Set("UserID", validateResp.UserID)
		c.Set("UserName", validateResp.Username)

		c.Next()
	}
}
