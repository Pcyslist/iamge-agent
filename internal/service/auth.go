package service

import (
	"errors"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"com.hihonor.imageagent/internal/config"
	"com.hihonor.imageagent/internal/errorx"
)

type MyClaims struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}

func AuthMiddleware() gin.HandlerFunc {
	cfg := config.Get()

	return func(c *gin.Context) {
		if isUAAllowed(c.GetHeader(config.HeaderUserAgent), cfg.Auth.UAWhiteList) {
			c.Next()
			return
		}

		token := strings.TrimPrefix(getHeader(c, config.HeaderXToken), "Bearer ")
		if token == "" {
			c.JSON(errorx.ErrMissingToken.StatusCode, errorx.ErrMissingToken)
			c.Abort()
			return
		}

		userID := getHeader(c, config.HeaderXUDID)
		if userID == "" {
			c.JSON(errorx.ErrMissingUDID.StatusCode, errorx.ErrMissingUDID)
			c.Abort()
			return
		}

		if err := validateToken(token, cfg.Auth.JwtSecret, userID); err != nil {
			c.JSON(errorx.ErrInvalidToken.StatusCode, errorx.ErrInvalidToken)
			c.Abort()
			return
		}

		c.Next()
	}
}

func validateToken(tokenString, jwtSecret, udid string) error {
	token, err := jwt.ParseWithClaims(tokenString, &MyClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(jwtSecret), nil
	})

	if err != nil {
		return fmt.Errorf("failed to parse token: %w", err)
	}

	claims, ok := token.Claims.(*MyClaims)
	if !ok || !token.Valid {
		return errors.New("token is invalid or signature mismatch")
	}

	if udid != claims.UserID {
		return errors.New("user_id mismatch between android and token's id")
	}
	return nil
}

func isUAAllowed(ua string, uaWhiteList []string) bool {
	if ua = strings.ToLower(ua); ua == "" {
		return false
	}

	for _, uaWhite := range uaWhiteList {
		if strings.Contains(ua, strings.ToLower(uaWhite)) {
			return true
		}
	}
	return false
}

func getHeader(c *gin.Context, headers []string) string {
	for _, header := range headers {
		if v := c.GetHeader(header); v != "" {
			return v
		}
	}
	return ""
}
