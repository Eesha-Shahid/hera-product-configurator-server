package jwtutil

import (
	"errors"
	"time"

	"github.com/Southclaws/fault"
	"github.com/golang-jwt/jwt/v5"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/config"
)

type Claims struct {
	UserID string
	Role   string
	Email  string
	jwt.RegisteredClaims
}

func GenerateToken(userID, role string, email string) (string, error) {
	expirationTime := time.Now().Add(config.GetJwtExpiry())
	claims := &Claims{
		UserID: userID,
		Role:   role,
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   userID,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(config.GetJwtSecret())
	if err != nil {
		return "", fault.Wrap(err)
	}
	return tokenString, nil
}

func ValidateToken(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			err := errors.New("unexpected signing method: " + token.Header["alg"].(string))
			return nil, fault.Wrap(err)
		}
		return config.GetJwtSecret(), nil
	})

	if err != nil {
		return nil, fault.Wrap(err)
	}

	if !token.Valid {
		return nil, fault.Wrap(errors.New("invalid token"))
	}

	return claims, nil
}

func GenerateResetToken(email string) (string, error) {
	expirationTime := time.Now().Add(30 * time.Minute)
	claims := jwt.MapClaims{
		"email": email,
		"exp":   expirationTime.Unix(),
		"iat":   time.Now().Unix(),
		"sub":   "password_reset",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(config.GetJwtSecret())
}

func ValidateResetToken(tokenStr string) (string, error) {
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fault.Wrap(errors.New("unexpected signing method"))
		}
		return config.GetJwtSecret(), nil
	})
	if err != nil || !token.Valid {
		return "", fault.Wrap(errors.New("invalid or expired reset token"))
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || claims["sub"] != "password_reset" {
		return "", fault.Wrap(errors.New("invalid reset token claims"))
	}

	email, ok := claims["email"].(string)
	if !ok {
		return "", fault.Wrap(errors.New("email not found in token"))
	}

	return email, nil
}
