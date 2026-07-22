package usecases

import (
	"context"
	"testing"
	"time"

	"github.com/gofrs/uuid"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	appdtos "gdcpay-todolist/internal/application/dtos"
	"gdcpay-todolist/internal/domains/entities"
	"gdcpay-todolist/internal/infrastructure/config"
	"gdcpay-todolist/shared/constants"
	apperrors "gdcpay-todolist/shared/errors"
	"gdcpay-todolist/shared/helpers"
)

func setupAuthUsecase() (*authUsecaseImpl, *mockUserRepo, *mockTeamRepo) {
	userRepo := newMockUserRepo()
	teamRepo := newMockTeamRepo()

	repos := &mockRepos{user: userRepo, team: teamRepo}

	cfg := &config.AuthConfig{
		JWTSecret:   "test-secret-key",
		TokenExpiry: 24 * time.Hour,
	}

	uc := &authUsecaseImpl{repos: repos, sessionRepo: newMockSessionRepo(), cfg: cfg, logger: newLogger()}
	return uc, userRepo, teamRepo
}

func seedUser(repo *mockUserRepo, email, password string) *entities.User {
	hash, _ := helpers.HashPassword(password)
	user := &entities.User{
		ID: uuid.Must(uuid.NewV7()), TeamID: uuid.Must(uuid.NewV7()),
		Name: "Test User", Email: email, PasswordHash: hash,
	}
	repo.users[user.ID] = user
	repo.byEmail[user.Email] = user
	return user
}


func TestRegister_Success(t *testing.T) {
	uc, _, teamRepo := setupAuthUsecase()
	ctx := context.Background()

	teamID := uuid.Must(uuid.NewV7())
	teamRepo.teams[teamID] = &entities.Team{ID: teamID, Name: "Engineering"}

	out, err := uc.Register(ctx, appdtos.RegisterInput{
		TeamID: teamID, Name: "Bagas", Email: "bagas@test.com", Password: "secret123",
	})
	require.NoError(t, err)
	assert.Equal(t, "Bagas", out.Name)
	assert.Equal(t, "bagas@test.com", out.Email)
	assert.Equal(t, teamID, out.TeamID)
	assert.NotEqual(t, uuid.Nil, out.ID)
}

func TestRegister_TeamNotFound(t *testing.T) {
	uc, _, _ := setupAuthUsecase()
	ctx := context.Background()

	_, err := uc.Register(ctx, appdtos.RegisterInput{
		TeamID: uuid.Must(uuid.NewV7()), Name: "X", Email: "x@t.com", Password: "secret123",
	})
	require.Error(t, err)
	appErr := apperrors.AsAppError(err)
	require.NotNil(t, appErr)
	assert.Equal(t, constants.ErrCodeBadRequest, appErr.Code)
}


func TestLogin_Success(t *testing.T) {
	uc, userRepo, _ := setupAuthUsecase()
	ctx := context.Background()

	user := seedUser(userRepo, "login@test.com", "mypassword")

	out, err := uc.Login(ctx, appdtos.LoginInput{Email: "login@test.com", Password: "mypassword"})
	require.NoError(t, err)
	assert.NotEmpty(t, out.AccessToken)
	assert.Equal(t, "Bearer", out.TokenType)
	assert.Equal(t, int64((24 * time.Hour).Seconds()), out.ExpiresIn)
	assert.Equal(t, user.ID, out.UserID)
	assert.Equal(t, user.TeamID, out.TeamID)
}

func TestLogin_WrongEmail(t *testing.T) {
	uc, _, _ := setupAuthUsecase()
	ctx := context.Background()

	_, err := uc.Login(ctx, appdtos.LoginInput{Email: "nobody@test.com", Password: "x"})
	require.Error(t, err)
	appErr := apperrors.AsAppError(err)
	require.NotNil(t, appErr)
	assert.Equal(t, constants.ErrCodeUnauthorized, appErr.Code)
}

func TestLogin_WrongPassword(t *testing.T) {
	uc, userRepo, _ := setupAuthUsecase()
	ctx := context.Background()

	seedUser(userRepo, "user@test.com", "correct")

	_, err := uc.Login(ctx, appdtos.LoginInput{Email: "user@test.com", Password: "wrong"})
	require.Error(t, err)
	appErr := apperrors.AsAppError(err)
	require.NotNil(t, appErr)
	assert.Equal(t, constants.ErrCodeUnauthorized, appErr.Code)
}


func TestValidateToken_Success(t *testing.T) {
	uc, userRepo, _ := setupAuthUsecase()
	ctx := context.Background()

	user := seedUser(userRepo, "valid@test.com", "pass1234")

	loginOut, err := uc.Login(ctx, appdtos.LoginInput{Email: "valid@test.com", Password: "pass1234"})
	require.NoError(t, err)

	claims, err := uc.ValidateToken(ctx, loginOut.AccessToken)
	require.NoError(t, err)
	assert.Equal(t, user.ID, claims.UserID)
	assert.Equal(t, user.TeamID, claims.TeamID)
}

func TestValidateToken_Expired(t *testing.T) {
	uc, _, _ := setupAuthUsecase()

	now := time.Now()
	claims := entities.AuthClaims{
		UserID: uuid.Must(uuid.NewV7()),
		TeamID: uuid.Must(uuid.NewV7()),
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now.Add(-48 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(now.Add(-24 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, _ := token.SignedString([]byte("test-secret-key"))

	_, err := uc.ValidateToken(context.Background(), signed)
	assert.Error(t, err)
}

func TestValidateToken_InvalidSignature(t *testing.T) {
	uc, _, _ := setupAuthUsecase()

	now := time.Now()
	claims := entities.AuthClaims{
		UserID: uuid.Must(uuid.NewV7()),
		TeamID: uuid.Must(uuid.NewV7()),
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, _ := token.SignedString([]byte("wrong-secret"))

	_, err := uc.ValidateToken(context.Background(), signed)
	assert.Error(t, err)
}

func TestValidateToken_Malformed(t *testing.T) {
	uc, _, _ := setupAuthUsecase()

	_, err := uc.ValidateToken(context.Background(), "not-a-jwt")
	assert.Error(t, err)
}

func TestValidateToken_RoundTrip_LoginToClaims(t *testing.T) {
	uc, userRepo, _ := setupAuthUsecase()
	ctx := context.Background()

	user := seedUser(userRepo, "roundtrip@test.com", "pass1234")

	loginOut, _ := uc.Login(ctx, appdtos.LoginInput{Email: "roundtrip@test.com", Password: "pass1234"})
	claims, _ := uc.ValidateToken(ctx, loginOut.AccessToken)

	assert.Equal(t, user.ID, claims.UserID)
	assert.Equal(t, user.TeamID, claims.TeamID)
}
