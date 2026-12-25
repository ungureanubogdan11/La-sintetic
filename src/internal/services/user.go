package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ungureanubogdan11/La-sintetic/src/internal/apperror"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/models"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/repositories"
)

const (
	maxNameLength  = 100
	maxEmailLength = 255
)

type UserService struct {
	users *repositories.UserRepository
}

func NewUserService(users *repositories.UserRepository) *UserService {
	return &UserService{users: users}
}

type AccountChanges struct {
	Name  *string
	Email *string
	Role  *models.Role
}

func (s *UserService) List(ctx context.Context, f repositories.UserFilter, limit, offset int) ([]models.User, int64, error) {
	invalid := map[string]string{}
	f.Query = cleanText(f.Query, "q", maxEmailLength, invalid)
	if len(invalid) > 0 {
		return nil, 0, apperror.InvalidFields(invalid)
	}
	return s.users.List(ctx, f, limit, offset)
}

func (s *UserService) Update(ctx context.Context, admin *models.User, id uint64, changes AccountChanges) (*models.User, error) {
	if err := cleanAccount(changes.Name, changes.Email); err != nil {
		return nil, err
	}

	user, err := s.users.Update(ctx, id, func(user *models.User, otherAdmins int) error {
		if changes.Role != nil && *changes.Role != user.Role {
			if user.ID == admin.ID {
				return apperror.Conflict("admins cannot change their own role")
			}
			if user.Role == models.RoleAdmin && otherAdmins == 0 {
				return errLastAdmin
			}
		}
		setIfPresent(&user.Name, changes.Name)
		setIfPresent(&user.Email, changes.Email)
		setIfPresent(&user.Role, changes.Role)
		return nil
	})
	if errors.Is(err, repositories.ErrDuplicate) {
		return nil, errEmailTaken
	}
	if err != nil {
		return nil, userError("update user", err)
	}
	return user, nil
}

func (s *UserService) Deactivate(ctx context.Context, admin *models.User, id uint64) (*models.User, error) {
	user, err := s.users.Deactivate(ctx, id, time.Now().UTC(),
		func(user *models.User, otherAdmins int, upcomingMatches int64) error {
			switch {
			case user.ID == admin.ID:
				return apperror.Conflict("admins cannot deactivate their own account")
			case user.DeactivatedAt != nil:
				return apperror.Conflict("account is already deactivated")
			case otherAdmins == 0:
				return errLastAdmin
			case upcomingMatches > 0:
				return apperror.Conflict("user still organizes upcoming matches, cancel or delete them first")
			}
			return nil
		})
	if err != nil {
		return nil, userError("deactivate user", err)
	}
	return user, nil
}

func (s *UserService) Reactivate(ctx context.Context, id uint64) (*models.User, error) {
	user, err := s.users.Update(ctx, id, func(user *models.User, _ int) error {
		if user.DeactivatedAt == nil {
			return apperror.Conflict("account is not deactivated")
		}
		user.DeactivatedAt = nil
		return nil
	})
	if err != nil {
		return nil, userError("reactivate user", err)
	}
	return user, nil
}

var (
	errLastAdmin  = apperror.Conflict("at least one active admin must remain")
	errEmailTaken = apperror.Conflict("email is already registered")
)

func cleanAccount(name, email *string) error {
	if name != nil {
		invalid := map[string]string{}
		*name = cleanText(*name, "name", maxNameLength, invalid)
		if *name == "" {
			invalid["name"] = "is required"
		}
		if len(invalid) > 0 {
			return apperror.InvalidFields(invalid)
		}
	}
	if email != nil {
		*email = strings.ToLower(*email)
	}
	return nil
}

func userError(action string, err error) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return apperror.NotFound("user not found")
	}
	return fmt.Errorf("%s: %w", action, err)
}
