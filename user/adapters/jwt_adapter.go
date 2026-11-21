package adapters

import (
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"go_talen/user/core"
)

// JwtTokenService ออก JWT 
type JwtTokenService struct {
	secret []byte
	ttl    time.Duration
}

func NewJwtTokenService(secret string, ttl time.Duration) core.TokenService {
	return &JwtTokenService{
		secret: []byte(secret),
		ttl:    ttl,
	}
}

func (s *JwtTokenService) Generate(user core.User) (string, int64, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"user_id":     strconv.Itoa(int(user.ID)),
		"email":   user.Email,
		"role_id": user.RoleID,
		"iat":     now.Unix(),
		"exp":     now.Add(s.ttl).Unix(),
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
	if err != nil {
		return "", 0, err
	}
	return token, int64(s.ttl.Seconds()), nil
}
