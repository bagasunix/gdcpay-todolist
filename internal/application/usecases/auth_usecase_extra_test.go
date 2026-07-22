package usecases

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gofrs/uuid"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	appdtos "gdcpay-todolist/internal/application/dtos"
	"gdcpay-todolist/internal/domains/entities"
	"gdcpay-todolist/internal/domains/repositories"
	"gdcpay-todolist/internal/infrastructure/config"
	"gdcpay-todolist/shared/constants"
	apperrors "gdcpay-todolist/shared/errors"
)


func TestRegister_CreateUserError(t *testing.T) {
	userRepo := &errorUserRepo{
		mockUserRepo: newMockUserRepo(),
		createFn: func(_ context.Context, _ *entities.User) error {
			return errors.New("duplicate email")
		},
	}
	teamRepo := newMockTeamRepo()

	teamID := uuid.Must(uuid.NewV7())
	teamRepo.teams[teamID] = &entities.Team{ID: teamID, Name: "T"}

	repos := &mockRepos{user: userRepo, team: teamRepo}
	cfg := &config.AuthConfig{JWTSecret: "s", TokenExpiry: time.Hour}
	uc := &authUsecaseImpl{repos: repos, cfg: cfg, logger: newLogger()}

	_, err := uc.Register(context.Background(), appdtos.RegisterInput{
		TeamID: teamID, Name: "X", Email: "x@t.com", Password: "secret123",
	})
	assert.Error(t, err)
}


func TestLogin_FindByEmailError(t *testing.T) {
	userRepo := &errorUserRepo{
		mockUserRepo: newMockUserRepo(),
		findFn: func(_ context.Context, _ string) repositories.SingleResult[*entities.User] {
			return repositories.SingleResult[*entities.User]{Error: errors.New("db error")}
		},
	}

	repos := &mockRepos{user: userRepo, team: newMockTeamRepo()}
	cfg := &config.AuthConfig{JWTSecret: "s", TokenExpiry: time.Hour}
	uc := &authUsecaseImpl{repos: repos, cfg: cfg, logger: newLogger()}

	_, err := uc.Login(context.Background(), appdtos.LoginInput{Email: "x@t.com", Password: "p"})
	require.Error(t, err)
	appErr := apperrors.AsAppError(err)
	require.NotNil(t, appErr)
	assert.Equal(t, constants.ErrCodeUnauthorized, appErr.Code)
}


func TestValidateToken_InvalidSigningMethod(t *testing.T) {
	cfg := &config.AuthConfig{JWTSecret: "test-secret", TokenExpiry: time.Hour}
	repos := &mockRepos{user: newMockUserRepo(), team: newMockTeamRepo()}
	uc := &authUsecaseImpl{repos: repos, cfg: cfg, logger: newLogger()}

	claims := entities.AuthClaims{
		UserID: uuid.Must(uuid.NewV7()), TeamID: uuid.Must(uuid.NewV7()),
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
	signed, _ := token.SignedString(jwt.UnsafeAllowNoneSignatureType)

	_, err := uc.ValidateToken(context.Background(), signed)
	assert.Error(t, err)
}

func TestValidateToken_ValidToken(t *testing.T) {
	cfg := &config.AuthConfig{JWTSecret: "my-secret", TokenExpiry: time.Hour}
	repos := &mockRepos{user: newMockUserRepo(), team: newMockTeamRepo()}
	sessionRepo := newMockSessionRepo()
	uc := &authUsecaseImpl{repos: repos, sessionRepo: sessionRepo, cfg: cfg, logger: newLogger()}

	userID := uuid.Must(uuid.NewV7())
	teamID := uuid.Must(uuid.NewV7())
	sessionID := uuid.Must(uuid.NewV7()).String()

	claims := entities.AuthClaims{
		UserID: userID, TeamID: teamID,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        sessionID,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, _ := token.SignedString([]byte("my-secret"))

	require.NoError(t, sessionRepo.Save(context.Background(), sessionID, userID.String(), time.Hour))

	got, err := uc.ValidateToken(context.Background(), signed)
	require.NoError(t, err)
	assert.Equal(t, userID, got.UserID)
	assert.Equal(t, teamID, got.TeamID)
}
