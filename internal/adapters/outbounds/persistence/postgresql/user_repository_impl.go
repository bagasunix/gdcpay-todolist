package postgresql

import (
	"context"
	"errors"
	"strings"

	"github.com/gofrs/uuid"
	"gorm.io/gorm"

	"gdcpay-todolist/internal/adapters/outbounds/persistence/models"
	"gdcpay-todolist/internal/domains/entities"
	"gdcpay-todolist/internal/domains/repositories"
	apperrors "gdcpay-todolist/shared/errors"
)

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "duplicate key") ||
		strings.Contains(err.Error(), "unique_violation") ||
		strings.Contains(err.Error(), "violates unique constraint")
}

type userRepository struct {
	db *gorm.DB
}

func (r *userRepository) Create(ctx context.Context, user *entities.User) error {
	model := models.UserModelFromEntity(user)
	if err := dbFromContext(ctx, r.db).Create(model).Error; err != nil {
		if isUniqueViolation(err) {
			return apperrors.ErrConflict("email already registered")
		}
		return apperrors.ErrDatabase(err)
	}
	*user = *model.ToEntity()
	return nil
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) repositories.SingleResult[*entities.User] {
	var model models.UserModel
	err := dbFromContext(ctx, r.db).Where("email = ?", email).First(&model).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return repositories.SingleResult[*entities.User]{Error: apperrors.ErrNotFound("user")}
		}
		return repositories.SingleResult[*entities.User]{Error: apperrors.ErrDatabase(err)}
	}
	return repositories.SingleResult[*entities.User]{Value: model.ToEntity()}
}

func (r *userRepository) FindByID(ctx context.Context, id uuid.UUID) repositories.SingleResult[*entities.User] {
	var model models.UserModel
	err := dbFromContext(ctx, r.db).Where("id = ?", id).First(&model).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return repositories.SingleResult[*entities.User]{Error: apperrors.ErrNotFound("user")}
		}
		return repositories.SingleResult[*entities.User]{Error: apperrors.ErrDatabase(err)}
	}
	return repositories.SingleResult[*entities.User]{Value: model.ToEntity()}
}

func NewUserRepository(db *gorm.DB) repositories.UserRepository {
	return &userRepository{db: db}
}
