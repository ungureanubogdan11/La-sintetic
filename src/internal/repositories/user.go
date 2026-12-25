package repositories

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/ungureanubogdan11/La-sintetic/src/internal/models"
)

var (
	ErrNotFound  = errors.New("record not found")
	ErrDuplicate = errors.New("record already exists")

	ErrUserDeactivated = errors.New("user account is deactivated")
)

type UserSort string

const (
	SortUserName      UserSort = "name"
	SortUserCreatedAt UserSort = "created_at"
)

type UserFilter struct {
	Query  string
	Role   models.Role
	Active *bool
	Sort   UserSort
	Desc   bool
}

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
	err := r.db.WithContext(ctx).Create(user).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return ErrDuplicate
	}
	return err
}

func (r *UserRepository) FindByID(ctx context.Context, id uint64) (*models.User, error) {
	return r.first(ctx, "id = ?", id)
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	return r.first(ctx, "lower(email) = lower(?)", email)
}

func (r *UserRepository) BumpTokenVersion(ctx context.Context, id uint64) error {
	return r.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", id).
		UpdateColumn("token_version", gorm.Expr("token_version + 1")).Error
}

func (r *UserRepository) first(ctx context.Context, query string, args ...any) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).Where(query, args...).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindProfile(ctx context.Context, id uint64, viewer Viewer) (*models.UserProfile, error) {
	var profile models.UserProfile
	err := r.db.WithContext(ctx).Table("users").Select("users.*, visibility.visible").
		Joins(visibilityJoin, viewer.IsAdmin, viewer.ID, viewer.ID).
		Where("users.id = ?", id).Take(&profile).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *UserRepository) List(ctx context.Context, f UserFilter, limit, offset int) ([]models.User, int64, error) {
	q := r.db.WithContext(ctx).Model(&models.User{})
	if f.Query != "" {
		pattern := "%" + likeEscaper.Replace(f.Query) + "%"
		q = q.Where("(name ILIKE ? OR email ILIKE ?)", pattern, pattern)
	}
	if f.Role != "" {
		q = q.Where("role = ?", f.Role)
	}
	if f.Active != nil {
		q = q.Where("(deactivated_at IS NULL) = ?", *f.Active)
	}
	q = q.Session(&gorm.Session{})

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	direction := "ASC"
	if f.Desc {
		direction = "DESC"
	}
	order := `name COLLATE "ro-x-icu" ` + direction + ", id"
	if f.Sort == SortUserCreatedAt {
		order = "created_at " + direction + ", id " + direction
	}
	users := []models.User{}
	err := q.Order(order).Limit(limit).Offset(offset).Find(&users).Error
	return users, total, err
}

func (r *UserRepository) Update(ctx context.Context, id uint64, change func(user *models.User, otherAdmins int) error) (*models.User, error) {
	var user *models.User
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var otherAdmins int
		var err error
		user, otherAdmins, err = lockUserAndAdmins(tx, id)
		if err != nil {
			return err
		}
		if err := change(user, otherAdmins); err != nil {
			return err
		}
		err = tx.Save(user).Error
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return ErrDuplicate
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *UserRepository) UpdateOwn(ctx context.Context, id uint64, change func(user *models.User) error) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate}).
			Where("deactivated_at IS NULL").Take(&user, "id = ?", id).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrUserDeactivated
		}
		if err != nil {
			return err
		}
		if err := change(&user); err != nil {
			return err
		}
		err = tx.Save(&user).Error
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return ErrDuplicate
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) Deactivate(
	ctx context.Context, id uint64, now time.Time,
	check func(user *models.User, otherAdmins int, upcomingMatches int64) error,
) (*models.User, error) {
	var user *models.User
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var otherAdmins int
		var err error
		user, otherAdmins, err = lockUserAndAdmins(tx, id)
		if err != nil {
			return err
		}

		upcoming := tx.Model(&models.Match{}).
			Where("status = ? AND starts_at > ?", models.MatchScheduled, now).
			Session(&gorm.Session{})
		var organized int64
		if err := upcoming.Where("organizer_id = ?", id).Count(&organized).Error; err != nil {
			return err
		}
		if err := check(user, otherAdmins, organized); err != nil {
			return err
		}

		signedUp := tx.Model(&models.Registration{}).Select("match_id").
			Where("user_id = ? AND status <> ?", id, models.RegistrationWithdrawn)
		var matches []models.Match
		err = upcoming.Where("id IN (?)", signedUp).Order("id").
			Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate}).
			Find(&matches).Error
		if err != nil {
			return err
		}
		for _, match := range matches {
			if err := withdraw(tx, match.ID, id); err != nil && !errors.Is(err, ErrNotSignedUp) {
				return err
			}
		}

		user.DeactivatedAt = &now
		user.TokenVersion++
		return tx.Save(user).Error
	})
	if err != nil {
		return nil, err
	}
	return user, nil
}

func lockUserAndAdmins(tx *gorm.DB, id uint64) (*models.User, int, error) {
	var locked []models.User
	err := tx.Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate}).
		Where("id = ? OR (role = ? AND deactivated_at IS NULL)", id, models.RoleAdmin).
		Order("id").Find(&locked).Error
	if err != nil {
		return nil, 0, err
	}
	var user *models.User
	otherAdmins := 0
	for i := range locked {
		if locked[i].ID == id {
			user = &locked[i]
		} else {
			otherAdmins++
		}
	}
	if user == nil {
		return nil, 0, ErrNotFound
	}
	return user, otherAdmins, nil
}

func lockActiveUser(tx *gorm.DB, id uint64) error {
	var user models.User
	err := tx.Clauses(clause.Locking{Strength: clause.LockingStrengthShare}).
		Select("id").Where("deactivated_at IS NULL").Take(&user, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrUserDeactivated
	}
	return err
}
