package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/ungureanubogdan11/La-sintetic/src/internal/apperror"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/models"
	"github.com/ungureanubogdan11/La-sintetic/src/internal/repositories"
)

const (
	maxVenueLength  = 150
	maxCityLength   = 100
	maxReasonLength = 500
	maxDuration     = 6 * time.Hour
	minTotalPrice   = 100       // 1 leu
	maxTotalPrice   = 1_000_000 // 10,000 lei
)

type MatchService struct {
	matches *repositories.MatchRepository
}

func NewMatchService(matches *repositories.MatchRepository) *MatchService {
	return &MatchService{matches: matches}
}

type NewMatch struct {
	Venue      string
	City       string
	StartsAt   time.Time
	EndsAt     time.Time
	Format     models.MatchFormat
	TotalPrice int
}

type MatchChanges struct {
	Venue      *string
	City       *string
	StartsAt   *time.Time
	EndsAt     *time.Time
	TotalPrice *int
}

func (s *MatchService) Create(ctx context.Context, organizer *models.User, in NewMatch) (*models.MatchDetails, error) {
	match := &models.Match{
		OrganizerID: organizer.ID,
		Venue:       in.Venue,
		City:        in.City,
		StartsAt:    in.StartsAt,
		EndsAt:      in.EndsAt,
		Format:      in.Format,
		TotalPrice:  in.TotalPrice,
		Status:      models.MatchScheduled,
	}
	if err := normalizeMatch(match, time.Now()); err != nil {
		return nil, err
	}
	err := s.matches.Create(ctx, match)
	if errors.Is(err, repositories.ErrUserDeactivated) {
		return nil, errAccountDeactivated
	}
	if err != nil {
		return nil, fmt.Errorf("create match: %w", err)
	}
	return s.Get(ctx, organizer, match.ID)
}

func (s *MatchService) Get(ctx context.Context, viewer *models.User, id uint64) (*models.MatchDetails, error) {
	match, err := s.matches.FindDetails(ctx, id, asViewer(viewer))
	if err != nil {
		return nil, matchError("load match", err)
	}
	return match, nil
}

func (s *MatchService) ListUpcoming(ctx context.Context, viewer *models.User, f repositories.MatchFilter, limit, offset int) ([]models.MatchDetails, int64, error) {
	f.State = models.StateUpcoming
	return s.List(ctx, viewer, f, limit, offset)
}

func (s *MatchService) List(ctx context.Context, viewer *models.User, f repositories.MatchFilter, limit, offset int) ([]models.MatchDetails, int64, error) {
	invalid := map[string]string{}
	f.Venue = cleanText(f.Venue, "q", maxVenueLength, invalid)
	f.City = cleanText(f.City, "city", maxCityLength, invalid)
	if len(invalid) > 0 {
		return nil, 0, apperror.InvalidFields(invalid)
	}
	return s.matches.List(ctx, asViewer(viewer), time.Now(), f, limit, offset)
}

func (s *MatchService) ListByOrganizer(ctx context.Context, organizer *models.User, limit, offset int) ([]models.MatchDetails, int64, error) {
	return s.matches.ListByOrganizer(ctx, asViewer(organizer), limit, offset)
}

func (s *MatchService) UpcomingCities(ctx context.Context) ([]string, error) {
	return s.matches.UpcomingCities(ctx, time.Now())
}

func (s *MatchService) Update(ctx context.Context, actor *models.User, id uint64, changes MatchChanges) (*models.MatchDetails, error) {
	err := s.matches.Update(ctx, id, func(match *models.Match) error {
		now := time.Now()
		if err := checkEditable(actor, match, now); err != nil {
			return err
		}
		setIfPresent(&match.Venue, changes.Venue)
		setIfPresent(&match.City, changes.City)
		setIfPresent(&match.StartsAt, changes.StartsAt)
		setIfPresent(&match.EndsAt, changes.EndsAt)
		setIfPresent(&match.TotalPrice, changes.TotalPrice)
		return normalizeMatch(match, now)
	})
	if err != nil {
		return nil, matchError("update match", err)
	}
	return s.Get(ctx, actor, id)
}

func (s *MatchService) Cancel(ctx context.Context, actor *models.User, id uint64, reason string) (*models.MatchDetails, error) {
	invalid := map[string]string{}
	reason = cleanText(reason, "reason", maxReasonLength, invalid)
	if len(invalid) > 0 {
		return nil, apperror.InvalidFields(invalid)
	}

	err := s.matches.Update(ctx, id, func(match *models.Match) error {
		now := time.Now()
		if err := checkEditable(actor, match, now); err != nil {
			return err
		}
		match.Status = models.MatchCancelled
		match.CancelledAt = &now
		if reason != "" {
			match.CancelReason = &reason
		}
		return nil
	})
	if err != nil {
		return nil, matchError("cancel match", err)
	}
	return s.Get(ctx, actor, id)
}

func (s *MatchService) Delete(ctx context.Context, actor *models.User, id uint64) error {
	err := s.matches.Delete(ctx, id, func(match *models.Match, signups int64) error {
		if err := checkOwner(actor, match); err != nil {
			return err
		}
		if signups > 0 && actor.Role != models.RoleAdmin {
			return apperror.Conflict("a match with sign-ups cannot be deleted, only cancelled")
		}
		return nil
	})
	if err != nil {
		return matchError("delete match", err)
	}
	return nil
}

func checkOwner(actor *models.User, match *models.Match) error {
	if actor.Role != models.RoleAdmin && actor.ID != match.OrganizerID {
		return apperror.Forbidden("only the organizer can manage this match")
	}
	return nil
}

func checkEditable(actor *models.User, match *models.Match, now time.Time) error {
	if err := checkOwner(actor, match); err != nil {
		return err
	}
	return checkUpcoming(match, now)
}

func checkUpcoming(match *models.Match, now time.Time) error {
	switch match.State(now) {
	case models.StateUpcoming:
		return nil
	case models.StateCancelled:
		return apperror.Conflict("match is cancelled")
	default:
		return apperror.Conflict("match has already started")
	}
}

func normalizeMatch(match *models.Match, now time.Time) error {
	invalid := map[string]string{}

	match.Venue = cleanText(match.Venue, "venue", maxVenueLength, invalid)
	if match.Venue == "" && invalid["venue"] == "" {
		invalid["venue"] = "is required"
	}
	match.City = cleanText(match.City, "city", maxCityLength, invalid)
	if match.City == "" && invalid["city"] == "" {
		invalid["city"] = "is required"
	}
	if !match.StartsAt.After(now) {
		invalid["starts_at"] = "must be in the future"
	}
	if !match.EndsAt.After(match.StartsAt) {
		invalid["ends_at"] = "must be after starts_at"
	} else if match.EndsAt.Sub(match.StartsAt) > maxDuration {
		invalid["ends_at"] = fmt.Sprintf("must be within %d hours of starts_at", int(maxDuration.Hours()))
	}
	if match.TotalPrice < minTotalPrice || match.TotalPrice > maxTotalPrice {
		invalid["total_price"] = fmt.Sprintf("must be between %d and %d bani", minTotalPrice, maxTotalPrice)
	}

	if len(invalid) > 0 {
		return apperror.InvalidFields(invalid)
	}
	return nil
}

func cleanText(text, field string, maxLength int, invalid map[string]string) string {
	text = strings.Join(strings.Fields(text), " ")
	switch {
	case !utf8.ValidString(text) || strings.ContainsFunc(text, unicode.IsControl):
		invalid[field] = "contains invalid characters"
	case utf8.RuneCountInString(text) > maxLength:
		invalid[field] = fmt.Sprintf("must be at most %d characters", maxLength)
	}
	return text
}

func asViewer(user *models.User) repositories.Viewer {
	if user == nil {
		return repositories.Viewer{}
	}
	return repositories.Viewer{ID: user.ID, IsAdmin: user.Role == models.RoleAdmin}
}

func setIfPresent[T any](dst *T, value *T) {
	if value != nil {
		*dst = *value
	}
}

func matchError(action string, err error) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return apperror.NotFound("match not found")
	}
	return fmt.Errorf("%s: %w", action, err)
}
