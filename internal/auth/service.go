package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"realestate/pkg/db"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailTaken      = errors.New("email already in use")
	ErrInvalidCreds    = errors.New("invalid credentials")
	ErrRefreshNotFound = errors.New("refresh token not found")
)

type Service struct {
	store     db.Store
	jwtSecret []byte
	// configurable expirations
	accessExpMin  int
	refreshExpDay int
}

func NewService(store db.Store, jwtSecret string) *Service {
	ami := 60
	rdays := 30
	if v := os.Getenv("ACCESS_TOKEN_EXP_MIN"); v != "" {
		if x, err := strconv.Atoi(v); err == nil && x > 0 {
			ami = x
		}
	}
	if v := os.Getenv("REFRESH_TOKEN_EXP_DAYS"); v != "" {
		if x, err := strconv.Atoi(v); err == nil && x > 0 {
			rdays = x
		}
	}

	return &Service{
		store:         store,
		jwtSecret:     []byte(jwtSecret),
		accessExpMin:  ami,
		refreshExpDay: rdays,
	}
}

type Tokens struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
}

func (s *Service) Register(ctx context.Context, email, password, name string) (*db.User, *Tokens, error) {
	if existing, _ := s.store.GetUserByEmail(email); existing != nil {
		return nil, nil, ErrEmailTaken
	}
	pwHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, nil, err
	}

	user := &db.User{
		ID:           uuid.NewString(),
		Email:        email,
		PasswordHash: string(pwHash),
		Name:         name,
		Role:         "renter",
	}
	if err := s.store.CreateUser(user); err != nil {
		return nil, nil, err
	}

	toks, err := s.createTokens(user.ID)
	if err != nil {
		return nil, nil, err
	}
	return user, toks, nil
}

func (s *Service) Login(ctx context.Context, email, password string) (*db.User, *Tokens, error) {
	u, err := s.store.GetUserByEmail(email)
	if err != nil {
		return nil, nil, ErrInvalidCreds
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return nil, nil, ErrInvalidCreds
	}
	toks, err := s.createTokens(u.ID)
	if err != nil {
		return nil, nil, err
	}
	return u, toks, nil
}

func (s *Service) createTokens(userID string) (*Tokens, error) {
	now := time.Now().UTC()
	accessExp := now.Add(time.Duration(s.accessExpMin) * time.Minute)

	claims := jwt.MapClaims{
		"sub": userID,
		"iat": now.Unix(),
		"exp": accessExp.Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return nil, err
	}

	// generate secure refresh token (random hex + uuid)
	rb := make([]byte, 32)
	if _, err := rand.Read(rb); err != nil {
		return nil, err
	}
	refreshPlain := hex.EncodeToString(rb) + "." + uuid.NewString()
	refreshExp := now.Add(time.Duration(s.refreshExpDay) * 24 * time.Hour)

	rt := &db.RefreshToken{
		ID:        uuid.NewString(),
		UserID:    userID,
		Token:     refreshPlain,
		ExpiresAt: refreshExp,
		CreatedAt: now,
	}
	if err := s.store.SaveRefreshToken(rt); err != nil {
		return nil, err
	}

	return &Tokens{
		AccessToken:  signed,
		RefreshToken: refreshPlain,
		ExpiresAt:    accessExp,
	}, nil
}

func (s *Service) RefreshTokens(ctx context.Context, refreshToken string) (*Tokens, error) {
	rt, err := s.store.GetRefreshToken(refreshToken)
	if err != nil {
		return nil, ErrRefreshNotFound
	}
	if time.Now().UTC().After(rt.ExpiresAt) {
		_ = s.store.DeleteRefreshToken(refreshToken)
		return nil, ErrRefreshNotFound
	}

	if err := s.store.DeleteRefreshToken(refreshToken); err != nil {
		return nil, err
	}

	return s.createTokens(rt.UserID)
}
