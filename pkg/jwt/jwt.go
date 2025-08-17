package jwt

import (
	"errors"
	"github.com/golang-jwt/jwt/v5"
	"strconv"
	"time"
)

type Client struct {
	secret string
	expire int64
}

func NewClient(secret string, expire int64) *Client {
	return &Client{
		secret: secret,
		expire: expire,
	}
}

func (c *Client) NewToken(userId int64) (string, int64, error) {
	expireAt := time.Now().Add(time.Duration(c.expire) * time.Second)
	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(userId, 10),
		ExpiresAt: jwt.NewNumericDate(expireAt),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(c.secret))
	if err != nil {
		return "", 0, err
	}
	return tokenString, expireAt.Unix(), err
}

func (c *Client) Parse(tokenString string) (string, int64, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		return []byte(c.secret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		return "", 0, err
	}

	if !token.Valid {
		return "", 0, errors.New("invalid token")
	}

	subject, err := token.Claims.GetSubject()
	if err != nil {
		return "", 0, err
	}
	expiresAt, err := token.Claims.GetExpirationTime()
	if err != nil {
		return "", 0, err
	}

	return subject, expiresAt.Unix(), nil
}
