package services

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/ungureanubogdan11/La-sintetic/src/internal/apperror"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/models"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/repositories"
)

// bcrypt cannot hash passwords longer than this.
const maxPasswordBytes = 72

var errAccountDeactivated = apperror.Forbidden("account is deactivated")

type AuthService struct {
	users     *repositories.UserRepository
	secret    []byte
	ttl       time.Duration
	dummyHash []byte
}

type Session struct {
	Token     string
	ExpiresAt time.Time
	User      *models.User
}

type tokenClaims struct {
	Version int `json:"ver"`
	jwt.RegisteredClaims
}

func NewAuthService(users *repositories.UserRepository, secret string, ttl time.Duration) (*AuthService, error) {
	dummyHash, err := bcrypt.GenerateFromPassword([]byte("no such user"), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("prepare auth service: %w", err)
	}
	return &AuthService{users: users, secret: []byte(secret), ttl: ttl, dummyHash: dummyHash}, nil
}

func (s *AuthService) Register(ctx context.Context, name, email, password string) (*Session, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, apperror.InvalidFields(map[string]string{"name": "is required"})
	}
	if strings.ContainsFunc(name, unicode.IsControl) {
		return nil, apperror.InvalidFields(map[string]string{"name": "must not contain control characters"})
	}
	hash, err := hashPassword(password, "password")
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Name:         name,
		Email:        strings.ToLower(email),
		PasswordHash: hash,
		Role:         models.RoleMember,
		IsPublic:     true,
	}
	if err := s.users.Create(ctx, user); err != nil {
		if errors.Is(err, repositories.ErrDuplicate) {
			return nil, errEmailTaken
		}
		return nil, fmt.Errorf("create user: %w", err)
	}
	return s.newSession(user)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*Session, error) {
	invalid := apperror.Unauthorized("invalid email or password")

	user, err := s.users.FindByEmail(ctx, email)
	if errors.Is(err, repositories.ErrNotFound) {
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(password))
		return nil, invalid
	}
	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return nil, invalid
	}
	if err != nil {
		return nil, fmt.Errorf("check password: %w", err)
	}
	if user.DeactivatedAt != nil {
		return nil, errAccountDeactivated
	}
	return s.newSession(user)
}

func (s *AuthService) Authenticate(ctx context.Context, token string) (*models.User, error) {
	invalid := apperror.Unauthorized("invalid or expired token")

	var claims tokenClaims
	_, err := jwt.ParseWithClaims(token, &claims,
		func(*jwt.Token) (any, error) { return s.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, invalid
	}
	id, err := strconv.ParseUint(claims.Subject, 10, 63)
	if err != nil {
		return nil, invalid
	}

	user, err := s.users.FindByID(ctx, id)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, invalid
	}
	if err != nil {
		return nil, fmt.Errorf("load user: %w", err)
	}
	if claims.Version != user.TokenVersion || user.DeactivatedAt != nil {
		return nil, invalid
	}
	return user, nil
}

func (s *AuthService) Logout(ctx context.Context, userID uint64) error {
	if err := s.users.BumpTokenVersion(ctx, userID); err != nil {
		return fmt.Errorf("revoke tokens: %w", err)
	}
	return nil
}

func (s *AuthService) ChangePassword(ctx context.Context, userID uint64, current, next string) (*Session, error) {
	hash, err := hashPassword(next, "new_password")
	if err != nil {
		return nil, err
	}
	user, err := s.users.UpdateOwn(ctx, userID, func(user *models.User) error {
		if err := checkCurrentPassword(user, current); err != nil {
			return err
		}
		user.PasswordHash = hash
		user.TokenVersion++
		return nil
	})
	if err != nil {
		return nil, ownAccountError("change password", err)
	}
	return s.newSession(user)
}

func hashPassword(password, field string) (string, error) {
	if len(password) > maxPasswordBytes {
		return "", apperror.InvalidFields(map[string]string{
			field: fmt.Sprintf("must be at most %d bytes", maxPasswordBytes),
		})
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

func checkCurrentPassword(user *models.User, password string) error {
	err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return apperror.InvalidFields(map[string]string{"current_password": "is incorrect"})
	}
	if err != nil {
		return fmt.Errorf("check password: %w", err)
	}
	return nil
}

func (s *AuthService) newSession(user *models.User) (*Session, error) {
	now := time.Now().UTC().Truncate(time.Second)
	expiresAt := now.Add(s.ttl)

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, tokenClaims{
		Version: user.TokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(user.ID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}).SignedString(s.secret)
	if err != nil {
		return nil, fmt.Errorf("sign token: %w", err)
	}
	return &Session{Token: token, ExpiresAt: expiresAt, User: user}, nil
}
