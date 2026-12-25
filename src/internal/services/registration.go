package services

import (
	"context"
	"errors"
	"time"

	"github.com/ungureanubogdan11/La-sintetic/src/internal/apperror"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/models"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/repositories"
)

type RegistrationService struct {
	registrations *repositories.RegistrationRepository
	matches       *repositories.MatchRepository
}

func NewRegistrationService(registrations *repositories.RegistrationRepository, matches *repositories.MatchRepository) *RegistrationService {
	return &RegistrationService{registrations: registrations, matches: matches}
}

func (s *RegistrationService) Join(ctx context.Context, player *models.User, matchID uint64, position models.Position) (*models.RegistrationDetails, error) {
	registration, err := s.registrations.Join(ctx, matchID, player.ID, position,
		func(match *models.Match, confirmed int) (models.RegistrationStatus, error) {
			if err := checkUpcoming(match, time.Now()); err != nil {
				return "", err
			}
			if confirmed >= models.FormatSlots[match.Format].For(position) {
				return models.RegistrationWaitlisted, nil
			}
			return models.RegistrationConfirmed, nil
		})
	if errors.Is(err, repositories.ErrUserDeactivated) {
		return nil, errAccountDeactivated
	}
	if errors.Is(err, repositories.ErrDuplicate) {
		return nil, apperror.Conflict("already signed up for this match")
	}
	if err != nil {
		return nil, matchError("join match", err)
	}
	return registration, nil
}

func (s *RegistrationService) Withdraw(ctx context.Context, matchID, playerID uint64) error {
	err := s.registrations.Withdraw(ctx, matchID, playerID, func(match *models.Match) error {
		return checkUpcoming(match, time.Now())
	})
	if errors.Is(err, repositories.ErrNotSignedUp) {
		return apperror.NotFound("not signed up for this match")
	}
	if err != nil {
		return matchError("withdraw from match", err)
	}
	return nil
}

func (s *RegistrationService) ListByMatch(ctx context.Context, viewer *models.User, matchID uint64) ([]models.RegistrationDetails, error) {
	if _, err := s.matches.FindDetails(ctx, matchID, asViewer(viewer)); err != nil {
		return nil, matchError("load match", err)
	}
	return s.registrations.ListActive(ctx, matchID, asViewer(viewer))
}

func (s *RegistrationService) ListMatches(ctx context.Context, player *models.User, limit, offset int) ([]models.MatchDetails, int64, error) {
	return s.matches.ListByPlayer(ctx, asViewer(player), limit, offset)
}
