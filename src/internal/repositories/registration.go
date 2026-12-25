package repositories

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/ungureanubogdan11/La-sintetic/src/internal/models"
)

var ErrNotSignedUp = errors.New("user is not signed up for the match")

type RegistrationRepository struct {
	db *gorm.DB
}

func NewRegistrationRepository(db *gorm.DB) *RegistrationRepository {
	return &RegistrationRepository{db: db}
}

const waitlistPlaceSQL = `CASE WHEN reg.status = 'waitlisted' THEN (
	SELECT count(*) FROM registrations w
	WHERE w.match_id = reg.match_id AND w.position = reg.position AND w.status = 'waitlisted' AND w.id <= reg.id
) END`

func (r *RegistrationRepository) ListActive(ctx context.Context, matchID uint64, viewer Viewer) ([]models.RegistrationDetails, error) {
	registrations := []models.RegistrationDetails{}
	err := registrationDetails(r.db.WithContext(ctx), viewer).
		Where("reg.match_id = ? AND reg.status <> 'withdrawn'", matchID).
		Order("reg.status, reg.position, reg.id").
		Find(&registrations).Error
	return registrations, err
}

func (r *RegistrationRepository) Join(
	ctx context.Context, matchID, userID uint64, position models.Position,
	decide func(match *models.Match, confirmed int) (models.RegistrationStatus, error),
) (*models.RegistrationDetails, error) {
	var joined models.RegistrationDetails
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockActiveUser(tx, userID); err != nil {
			return err
		}
		match, err := lockMatch(tx, matchID)
		if err != nil {
			return err
		}
		var confirmed int64
		err = tx.Model(&models.Registration{}).
			Where("match_id = ? AND position = ? AND status = ?", matchID, position, models.RegistrationConfirmed).
			Count(&confirmed).Error
		if err != nil {
			return err
		}
		status, err := decide(match, int(confirmed))
		if err != nil {
			return err
		}
		registration := models.Registration{MatchID: matchID, UserID: userID, Position: position, Status: status}
		if err := tx.Create(&registration).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return ErrDuplicate
			}
			return err
		}
		return registrationDetails(tx, Viewer{ID: userID}).Where("reg.id = ?", registration.ID).Take(&joined).Error
	})
	if err != nil {
		return nil, err
	}
	return &joined, nil
}

func (r *RegistrationRepository) Withdraw(ctx context.Context, matchID, userID uint64, check func(*models.Match) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		match, err := lockMatch(tx, matchID)
		if err != nil {
			return err
		}
		if err := check(match); err != nil {
			return err
		}
		return withdraw(tx, matchID, userID)
	})
}

func withdraw(tx *gorm.DB, matchID, userID uint64) error {
	var registration models.Registration
	err := tx.Where("match_id = ? AND user_id = ? AND status <> ?", matchID, userID, models.RegistrationWithdrawn).
		Take(&registration).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotSignedUp
	}
	if err != nil {
		return err
	}

	freedSlot := registration.Status == models.RegistrationConfirmed
	if err := tx.Model(&registration).Update("status", models.RegistrationWithdrawn).Error; err != nil {
		return err
	}
	if !freedSlot {
		return nil
	}
	next := tx.Model(&models.Registration{}).Select("id").
		Where("match_id = ? AND position = ? AND status = ?", matchID, registration.Position, models.RegistrationWaitlisted).
		Order("id").Limit(1)
	return tx.Model(&models.Registration{}).Where("id = (?)", next).
		Update("status", models.RegistrationConfirmed).Error
}

func registrationDetails(db *gorm.DB, viewer Viewer) *gorm.DB {
	return db.Table("registrations reg").
		Joins("JOIN users ON users.id = reg.user_id").
		Joins(visibilityJoin, viewer.IsAdmin, viewer.ID, viewer.ID).
		Select("reg.*, users.name AS user_name, visibility.visible AS user_visible, " +
			"CASE WHEN users.deactivated_at IS NULL THEN users.avatar_url END AS user_avatar, " + waitlistPlaceSQL + " AS waitlist_place")
}
