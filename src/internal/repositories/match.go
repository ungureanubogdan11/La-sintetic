package repositories

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/ungureanubogdan11/La-sintetic/src/internal/models"
)

type MatchSort string

const (
	SortStartsAt MatchSort = "starts_at"
	SortCost     MatchSort = "cost"
)

type MatchFilter struct {
	Venue     string
	City      string
	From, To  time.Time
	State     models.MatchState
	Position  models.Position
	Available bool
	Sort      MatchSort
	Desc      bool
}

type MatchRepository struct {
	db *gorm.DB
}

func NewMatchRepository(db *gorm.DB) *MatchRepository {
	return &MatchRepository{db: db}
}

func (r *MatchRepository) Create(ctx context.Context, match *models.Match) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockActiveUser(tx, match.OrganizerID); err != nil {
			return err
		}
		return tx.Create(match).Error
	})
}

func (r *MatchRepository) FindDetails(ctx context.Context, id uint64, viewer Viewer) (*models.MatchDetails, error) {
	var match models.MatchDetails
	err := r.details(ctx, viewer).Where("matches.id = ?", id).Select(detailColumns).Take(&match).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &match, nil
}

func (r *MatchRepository) List(ctx context.Context, viewer Viewer, now time.Time, f MatchFilter, limit, offset int) ([]models.MatchDetails, int64, error) {
	q := r.details(ctx, viewer)
	switch f.State {
	case models.StateUpcoming:
		q = q.Where("matches.status = 'scheduled' AND matches.starts_at > ?", now)
	case models.StateInProgress:
		q = q.Where("matches.status = 'scheduled' AND matches.starts_at <= ? AND matches.ends_at > ?", now, now)
	case models.StateCompleted:
		q = q.Where("matches.status = 'scheduled' AND matches.ends_at <= ?", now)
	case models.StateCancelled:
		q = q.Where("matches.status = 'cancelled'")
	}
	if f.Venue != "" {
		q = q.Where("matches.venue ILIKE ?", "%"+likeEscaper.Replace(f.Venue)+"%")
	}
	if f.City != "" {
		q = q.Where("lower(matches.city) = lower(?)", f.City)
	}
	if !f.From.IsZero() {
		q = q.Where("matches.starts_at >= ?", f.From)
	}
	if !f.To.IsZero() {
		q = q.Where("matches.starts_at < ?", f.To)
	}

	freeGoalkeeper := "signups.confirmed_goalkeepers < " + slotsSQL(models.PositionGoalkeeper)
	freeField := "signups.confirmed_field < " + slotsSQL(models.PositionField)
	switch f.Position {
	case models.PositionGoalkeeper:
		q = q.Where(freeGoalkeeper)
	case models.PositionField:
		q = q.Where(freeField)
	}
	if f.Available {
		q = q.Where("(" + freeGoalkeeper + " OR " + freeField + ")")
	}

	direction := "ASC"
	if f.Desc {
		direction = "DESC"
	}
	order := "matches.starts_at " + direction + ", matches.id"
	if f.Sort == SortCost {
		order = "matches.total_price::numeric / NULLIF(signups.confirmed_goalkeepers + signups.confirmed_field, 0) " +
			direction + " NULLS LAST, matches.starts_at, matches.id"
	}
	return page(q, order, limit, offset)
}

func (r *MatchRepository) ListByOrganizer(ctx context.Context, organizer Viewer, limit, offset int) ([]models.MatchDetails, int64, error) {
	q := r.details(ctx, organizer).Where("matches.organizer_id = ?", organizer.ID)
	return page(q, "matches.starts_at DESC, matches.id DESC", limit, offset)
}

func (r *MatchRepository) ListByPlayer(ctx context.Context, player Viewer, limit, offset int) ([]models.MatchDetails, int64, error) {
	q := r.details(ctx, player).Where("reg.id IS NOT NULL")
	return page(q, "matches.starts_at DESC, matches.id DESC", limit, offset)
}

func (r *MatchRepository) UpcomingCities(ctx context.Context, now time.Time) ([]string, error) {
	cities := []string{}
	err := r.db.WithContext(ctx).Table("matches").
		Where("status = 'scheduled' AND starts_at > ?", now).
		Group("lower(city)").Order("lower(city)").
		Pluck("min(city)", &cities).Error
	return cities, err
}

func (r *MatchRepository) Update(ctx context.Context, id uint64, change func(*models.Match) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		match, err := lockMatch(tx, id)
		if err != nil {
			return err
		}
		if err := change(match); err != nil {
			return err
		}
		return tx.Save(match).Error
	})
}

func (r *MatchRepository) Delete(ctx context.Context, id uint64, check func(match *models.Match, signups int64) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		match, err := lockMatch(tx, id)
		if err != nil {
			return err
		}
		var signups int64
		err = tx.Model(&models.Registration{}).
			Where("match_id = ? AND status <> ?", id, models.RegistrationWithdrawn).
			Count(&signups).Error
		if err != nil {
			return err
		}
		if err := check(match, signups); err != nil {
			return err
		}
		return tx.Delete(match).Error
	})
}

func lockMatch(tx *gorm.DB, id uint64) (*models.Match, error) {
	var match models.Match
	err := tx.Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate}).Take(&match, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &match, nil
}

const detailColumns = "matches.*, users.name AS organizer_name, visibility.visible AS organizer_visible, signups.*, " +
	"reg.position AS my_position, reg.status AS my_status, " + waitlistPlaceSQL + " AS my_waitlist_place"

func (r *MatchRepository) details(ctx context.Context, viewer Viewer) *gorm.DB {
	return r.db.WithContext(ctx).Table("matches").
		Joins("JOIN users ON users.id = matches.organizer_id").
		Joins(visibilityJoin, viewer.IsAdmin, viewer.ID, viewer.ID).
		Joins(`CROSS JOIN LATERAL (
			SELECT count(*) FILTER (WHERE r.status = 'confirmed' AND r.position = 'goalkeeper') AS confirmed_goalkeepers,
			       count(*) FILTER (WHERE r.status = 'confirmed' AND r.position = 'field')      AS confirmed_field,
			       count(*) FILTER (WHERE r.status = 'waitlisted')                              AS waitlisted
			FROM registrations r
			WHERE r.match_id = matches.id
		) signups`).
		Joins("LEFT JOIN registrations reg ON reg.match_id = matches.id AND reg.user_id = ? AND reg.status <> 'withdrawn'", viewer.ID)
}

func page(q *gorm.DB, order string, limit, offset int) ([]models.MatchDetails, int64, error) {
	q = q.Session(&gorm.Session{})

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	matches := []models.MatchDetails{}
	err := q.Select(detailColumns).Order(order).Limit(limit).Offset(offset).Find(&matches).Error
	return matches, total, err
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func slotsSQL(position models.Position) string {
	cases := make([]string, 0, len(models.FormatSlots))
	for format, slots := range models.FormatSlots {
		cases = append(cases, fmt.Sprintf("WHEN '%s' THEN %d", format, slots.For(position)))
	}
	slices.Sort(cases)
	return "CASE matches.format " + strings.Join(cases, " ") + " END"
}
