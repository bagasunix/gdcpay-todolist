package usecases

import (
	"context"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/phuslu/log"

	"gdcpay-todolist/internal/adapters/outbounds/persistence/postgresql"
	appdtos "gdcpay-todolist/internal/application/dtos"
	"gdcpay-todolist/internal/application/mappers"
	"gdcpay-todolist/internal/domains/entities"
	"gdcpay-todolist/internal/domains/repositories"
	"gdcpay-todolist/internal/infrastructure/config"
	apperrors "gdcpay-todolist/shared/errors"
	"gdcpay-todolist/shared/helpers"
)

type AuthUsecase interface {
	Register(ctx context.Context, input appdtos.RegisterInput) (appdtos.RegisterOutput, error)
	Login(ctx context.Context, input appdtos.LoginInput) (appdtos.LoginOutput, error)
	ValidateToken(ctx context.Context, token string) (*entities.AuthClaims, error)
	Logout(ctx context.Context, sessionID string) error
}

type authUsecaseImpl struct {
	repos       postgresql.Repositories
	sessionRepo repositories.SessionRepository
	cfg         *config.AuthConfig
	logger      *log.Logger
}

func (u *authUsecaseImpl) Register(ctx context.Context, input appdtos.RegisterInput) (appdtos.RegisterOutput, error) {
	if teamResult := u.repos.GetTeam().FindByID(ctx, input.TeamID); teamResult.Error != nil {
		return appdtos.RegisterOutput{}, apperrors.ErrBadRequest("team not found")
	}

	hash, err := helpers.HashPassword(input.Password)
	if err != nil {
		return appdtos.RegisterOutput{}, apperrors.ErrInternal(err)
	}

	user := &entities.User{
		ID:           helpers.MustGenerateUUIDV7(),
		TeamID:       input.TeamID,
		Name:         input.Name,
		Email:        input.Email,
		PasswordHash: hash,
	}
	if err := u.repos.GetUser().Create(ctx, user); err != nil {
		return appdtos.RegisterOutput{}, err
	}

	return mappers.ToRegisterOutput(user), nil
}

func (u *authUsecaseImpl) Login(ctx context.Context, input appdtos.LoginInput) (appdtos.LoginOutput, error) {
	result := u.repos.GetUser().FindByEmail(ctx, input.Email)
	if result.Error != nil {
		return appdtos.LoginOutput{}, apperrors.ErrUnauthorized("invalid email or password")
	}
	user := result.Value

	if err := helpers.ComparePassword(user.PasswordHash, input.Password); err != nil {
		return appdtos.LoginOutput{}, apperrors.ErrUnauthorized("invalid email or password")
	}

	now := time.Now()
	sessionID := helpers.MustGenerateUUIDV4().String()
	claims := entities.AuthClaims{
		UserID: user.ID,
		TeamID: user.TeamID,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        sessionID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(u.cfg.TokenExpiry)),
		},
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(u.cfg.JWTSecret))
	if err != nil {
		return appdtos.LoginOutput{}, apperrors.ErrInternal(err)
	}

	if err := u.sessionRepo.Save(ctx, sessionID, user.ID.String(), u.cfg.TokenExpiry); err != nil {
		return appdtos.LoginOutput{}, err
	}

	return mappers.ToLoginOutput(signed, u.cfg.TokenExpiry, user), nil
}

func (u *authUsecaseImpl) ValidateToken(ctx context.Context, tokenStr string) (*entities.AuthClaims, error) {
	claims := &entities.AuthClaims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, apperrors.ErrUnauthorized("invalid signing method")
		}
		return []byte(u.cfg.JWTSecret), nil
	})
	if err != nil || !token.Valid {
		return nil, apperrors.ErrUnauthorized("invalid or expired token")
	}

	active, err := u.sessionRepo.Exists(ctx, claims.ID)
	if err != nil {
		return nil, err
	}
	if !active {
		return nil, apperrors.ErrUnauthorized("session revoked or expired")
	}

	return claims, nil
}

func (u *authUsecaseImpl) Logout(ctx context.Context, sessionID string) error {
	return u.sessionRepo.Delete(ctx, sessionID)
}

func NewAuthUsecase(repos postgresql.Repositories, sessionRepo repositories.SessionRepository, cfg *config.AuthConfig, logger *log.Logger) AuthUsecase {
	return &authUsecaseImpl{repos: repos, sessionRepo: sessionRepo, cfg: cfg, logger: logger}
}
