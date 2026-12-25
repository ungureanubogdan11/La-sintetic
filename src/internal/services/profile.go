package services

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"regexp"

	"github.com/ungureanubogdan11/La-sintetic/src/internal/apperror"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/models"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/picture"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/repositories"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/storage"
)

const maxParallelPictures = 2

var avatarName = regexp.MustCompile(`^[A-Z2-7]{26}\.jpg$`)

type ProfileService struct {
	users    *repositories.UserRepository
	files    *storage.Client
	decoding chan struct{}
}

func NewProfileService(users *repositories.UserRepository, files *storage.Client) *ProfileService {
	return &ProfileService{users: users, files: files, decoding: make(chan struct{}, maxParallelPictures)}
}

type ProfileChanges struct {
	Name            *string
	Email           *string
	IsPublic        *bool
	CurrentPassword string
}

func (s *ProfileService) Get(ctx context.Context, viewer *models.User, id uint64) (*models.User, error) {
	profile, err := s.users.FindProfile(ctx, id, asViewer(viewer))
	if err != nil {
		return nil, userError("load profile", err)
	}
	if !profile.Visible {
		if viewer == nil {
			return nil, apperror.Unauthorized("this profile is private, log in to continue")
		}
		return nil, apperror.Forbidden("this profile is private")
	}
	return &profile.User, nil
}

func (s *ProfileService) Update(ctx context.Context, userID uint64, changes ProfileChanges) (*models.User, error) {
	if err := cleanAccount(changes.Name, changes.Email); err != nil {
		return nil, err
	}
	user, err := s.users.UpdateOwn(ctx, userID, func(user *models.User) error {
		if changes.Email != nil && *changes.Email != user.Email {
			if err := checkCurrentPassword(user, changes.CurrentPassword); err != nil {
				return err
			}
		}
		setIfPresent(&user.Name, changes.Name)
		setIfPresent(&user.Email, changes.Email)
		setIfPresent(&user.IsPublic, changes.IsPublic)
		return nil
	})
	if errors.Is(err, repositories.ErrDuplicate) {
		return nil, errEmailTaken
	}
	if err != nil {
		return nil, ownAccountError("update profile", err)
	}
	return user, nil
}

func (s *ProfileService) SetAvatar(ctx context.Context, userID uint64, upload []byte) (*models.User, error) {
	resized, err := s.resize(ctx, upload)
	if err != nil {
		return nil, err
	}
	name := rand.Text() + ".jpg"
	if err := s.files.Put(ctx, name, "image/jpeg", resized); err != nil {
		return nil, storageError(err)
	}
	user, err := s.replaceAvatar(ctx, userID, &name)
	if err != nil {
		s.deleteFile(ctx, name)
		return nil, err
	}
	return user, nil
}

func (s *ProfileService) RemoveAvatar(ctx context.Context, userID uint64) (*models.User, error) {
	return s.replaceAvatar(ctx, userID, nil)
}

func (s *ProfileService) Avatar(ctx context.Context, name string) ([]byte, error) {
	notFound := apperror.NotFound("picture not found")
	if !avatarName.MatchString(name) {
		return nil, notFound
	}
	data, err := s.files.Get(ctx, name)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, notFound
	}
	if err != nil {
		return nil, storageError(err)
	}
	return data, nil
}

func (s *ProfileService) resize(ctx context.Context, upload []byte) ([]byte, error) {
	select {
	case s.decoding <- struct{}{}:
		defer func() { <-s.decoding }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	resized, err := picture.Resize(upload)
	switch {
	case errors.Is(err, picture.ErrUnsupported):
		return nil, apperror.Invalid("picture must be a JPEG, PNG or WebP image", nil)
	case errors.Is(err, picture.ErrTooLarge):
		return nil, apperror.Invalid("picture must have at most 25 megapixels", nil)
	case err != nil:
		return nil, fmt.Errorf("process picture: %w", err)
	}
	return resized, nil
}

func (s *ProfileService) replaceAvatar(ctx context.Context, userID uint64, name *string) (*models.User, error) {
	var old *string
	user, err := s.users.UpdateOwn(ctx, userID, func(user *models.User) error {
		old, user.AvatarFile = user.AvatarFile, name
		return nil
	})
	if err != nil {
		return nil, ownAccountError("change picture", err)
	}
	if old != nil {
		s.deleteFile(ctx, *old)
	}
	return user, nil
}

func (s *ProfileService) deleteFile(ctx context.Context, name string) {
	if err := s.files.Delete(context.WithoutCancel(ctx), name); err != nil {
		slog.WarnContext(ctx, "picture not deleted", "file", name, "err", err)
	}
}

func storageError(err error) error {
	return apperror.Unavailable("pictures are temporarily unavailable", err)
}

func ownAccountError(action string, err error) error {
	if errors.Is(err, repositories.ErrUserDeactivated) {
		return errAccountDeactivated
	}
	return fmt.Errorf("%s: %w", action, err)
}
