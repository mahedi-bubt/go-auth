package utils

import (
    "errors"
    "time"
    "github.com/golang-jwt/jwt/v5"
    "encoding/base64"
    "crypto/rand"
)

var (
    ErrInvalidToken = errors.New("invalid token")
)

type JWTClaims struct {
    UserID int    `json:"userId"`
    Role   string `json:"role"`
    jwt.RegisteredClaims
}

func GenerateJWT(secret string, userID int, role string, expiresIn time.Duration) (string, error) {
    claims := JWTClaims{
        UserID: userID,
        Role:   role,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiresIn)),
        },
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(secret))
}

func GenerateRefreshToken() (string, error) {
    // Generate a secure random string
    token := make([]byte, 32)
    if _, err := rand.Read(token); err != nil {
        return "", err
    }
    return base64.URLEncoding.EncodeToString(token), nil
}

// func ValidateJWT(tokenString, secret string) (*JWTClaims, error) {
//     token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
//         if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
//             return nil, ErrInvalidToken
//         }
//         return []byte(secret), nil
//     })

//     if err != nil {
//         return nil, err
//     }

//     if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
//         return claims, nil
//     }

//     return nil, ErrInvalidToken
// }


func ValidateJWT(tokenString, secret string) (jwt.MapClaims, error) {
	claims := jwt.MapClaims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}