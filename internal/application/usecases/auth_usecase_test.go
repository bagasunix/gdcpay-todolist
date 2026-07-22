package usecases

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/gofrs/uuid"
	"github.com/golang-jwt/jwt/v5"
	"github.com/phuslu/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gdcpay-todolist/internal/adapters/outbounds/persistence/postgresql"
	appdtos "gdcpay-todolist/internal/application/dtos"
	"gdcpay-todolist/internal/domains/entities"
	"gdcpay-todolist/internal/domains/repositories"
	"gdcpay-todolist/internal/infrastructure/config"
	"gdcpay-todolist/shared/constants"
	apperrors "gdcpay-todolist/shared/errors"
	"gdcpay-todolist/shared/helpers"
)

type authMockRepos struct {
	user repositories.UserRepository
	team repositories.TeamRepository
}

func (m *authMockRepos) GetUser() repositories.UserRepository       { return m.user }
func (m *authMockRepos) GetTeam() repositories.TeamRepository       { return m.team }
func (m *authMockRepos) GetTask() repositories.TaskRepository       { return nil }
func (m *authMockRepos) GetTaskLog() repositories.TaskLogRepository { return nil }
func (m *authMockRepos) GetTxManager() repositories.TxManager       { return nil }

var _ postgresql.Repositories = (*authMockRepos)(nil)

type authMockUserRepo struct {
	createFn      func(ctx context.Context, user *entities.User) error
	findByEmailFn func(ctx context.Context, email string) repositories.SingleResult[*entities.User]
	findByIDFn    func(ctx context.Context, id uuid.UUID) repositories.SingleResult[*entities.User]
}

func (r *authMockUserRepo) Create(ctx context.Context, user *entities.User) error {
	return r.createFn(ctx, user)
}
func (r *authMockUserRepo) FindByEmail(ctx context.Context, email string) repositories.SingleResult[*entities.User] {
	return r.findByEmailFn(ctx, email)
}
func (r *authMockUserRepo) FindByID(ctx context.Context, id uuid.UUID) repositories.SingleResult[*entities.User] {
	return r.findByIDFn(ctx, id)
}

type authMockTeamRepo struct {
	findByIDFn func(ctx context.Context, id uuid.UUID) repositories.SingleResult[*entities.Team]
}

func (r *authMockTeamRepo) FindByID(ctx context.Context, id uuid.UUID) repositories.SingleResult[*entities.Team] {
	return r.findByIDFn(ctx, id)
}

type authMockSessionRepo struct {
	saveFn   func(ctx context.Context, sessionID, userID string, ttl time.Duration) error
	existsFn func(ctx context.Context, sessionID string) (bool, error)
	deleteFn func(ctx context.Context, sessionID string) error
}

func (r *authMockSessionRepo) Save(ctx context.Context, sessionID, userID string, ttl time.Duration) error {
	return r.saveFn(ctx, sessionID, userID, ttl)
}
func (r *authMockSessionRepo) Exists(ctx context.Context, sessionID string) (bool, error) {
	return r.existsFn(ctx, sessionID)
}
func (r *authMockSessionRepo) Delete(ctx context.Context, sessionID string) error {
	if r.deleteFn != nil {
		return r.deleteFn(ctx, sessionID)
	}
	return nil
}

var _ repositories.SessionRepository = (*authMockSessionRepo)(nil)

func authDiscardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func authNewLogger() *log.Logger {
	return &log.Logger{}
}

func TestRegister_Success(t *testing.T) {
	teamID := uuid.Must(uuid.NewV7())

	uc := &authUsecaseImpl{
		repos: &authMockRepos{
			team: &authMockTeamRepo{
				findByIDFn: func(_ context.Context, id uuid.UUID) repositories.SingleResult[*entities.Team] {
					return repositories.SingleResult[*entities.Team]{Value: &entities.Team{ID: teamID, Name: "Engineering"}}
				},
			},
			user: &authMockUserRepo{
				createFn: func(_ context.Context, _ *entities.User) error { return nil },
			},
		},
		sessionRepo: &authMockSessionRepo{},
		cfg:         &config.AuthConfig{JWTSecret: "s", TokenExpiry: 24 * time.Hour},
		logger:      authNewLogger(),
	}

	out, err := uc.Register(context.Background(), appdtos.RegisterInput{
		TeamID: teamID, Name: "Bagas", Email: "bagas@test.com", Password: "secret123",
	})
	require.NoError(t, err)
	assert.Equal(t, "Bagas", out.Name)
	assert.Equal(t, "bagas@test.com", out.Email)
	assert.Equal(t, teamID, out.TeamID)
	assert.NotEqual(t, uuid.Nil, out.ID)
}

func TestRegister_TeamNotFound(t *testing.T) {
	uc := &authUsecaseImpl{
		repos: &authMockRepos{
			team: &authMockTeamRepo{
				findByIDFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.Team] {
					return repositories.SingleResult[*entities.Team]{Error: apperrors.ErrNotFound("team")}
				},
			},
		},
		cfg:    &config.AuthConfig{JWTSecret: "s", TokenExpiry: time.Hour},
		logger: authNewLogger(),
	}

	_, err := uc.Register(context.Background(), appdtos.RegisterInput{
		TeamID: uuid.Must(uuid.NewV7()), Name: "X", Email: "x@t.com", Password: "secret123",
	})
	require.Error(t, err)
	appErr := apperrors.AsAppError(err)
	require.NotNil(t, appErr)
	assert.Equal(t, constants.ErrCodeBadRequest, appErr.Code)
}

func TestRegister_CreateUserError(t *testing.T) {
	teamID := uuid.Must(uuid.NewV7())

	uc := &authUsecaseImpl{
		repos: &authMockRepos{
			team: &authMockTeamRepo{
				findByIDFn: func(_ context.Context, _ uuid.UUID) repositories.SingleResult[*entities.Team] {
					return repositories.SingleResult[*entities.Team]{Value: &entities.Team{ID: teamID}}
				},
			},
			user: &authMockUserRepo{
				createFn: func(_ context.Context, _ *entities.User) error {
					return apperrors.ErrConflict("duplicate email")
				},
			},
		},
		cfg:    &config.AuthConfig{JWTSecret: "s", TokenExpiry: time.Hour},
		logger: authNewLogger(),
	}

	_, err := uc.Register(context.Background(), appdtos.RegisterInput{
		TeamID: teamID, Name: "X", Email: "x@t.com", Password: "secret123",
	})
	assert.Error(t, err)
}

func TestLogin_Success(t *testing.T) {
	userID := uuid.Must(uuid.NewV7())
	teamID := uuid.Must(uuid.NewV7())
	hash, _ := helpers.HashPassword("mypassword")

	uc := &authUsecaseImpl{
		repos: &authMockRepos{
			user: &authMockUserRepo{
				findByEmailFn: func(_ context.Context, _ string) repositories.SingleResult[*entities.User] {
					return repositories.SingleResult[*entities.User]{Value: &entities.User{
						ID: userID, TeamID: teamID, Name: "Test", Email: "login@test.com", PasswordHash: hash,
					}}
				},
			},
		},
		sessionRepo: &authMockSessionRepo{
			saveFn: func(_ context.Context, _, _ string, _ time.Duration) error { return nil },
		},
		cfg:    &config.AuthConfig{JWTSecret: "s", TokenExpiry: 24 * time.Hour},
		logger: authNewLogger(),
	}

	out, err := uc.Login(context.Background(), appdtos.LoginInput{Email: "login@test.com", Password: "mypassword"})
	require.NoError(t, err)
	assert.NotEmpty(t, out.AccessToken)
	assert.Equal(t, "Bearer", out.TokenType)
	assert.Equal(t, int64((24 * time.Hour).Seconds()), out.ExpiresIn)
	assert.Equal(t, userID, out.UserID)
	assert.Equal(t, teamID, out.TeamID)
}

func TestLogin_WrongEmail(t *testing.T) {
	uc := &authUsecaseImpl{
		repos: &authMockRepos{
			user: &authMockUserRepo{
				findByEmailFn: func(_ context.Context, _ string) repositories.SingleResult[*entities.User] {
					return repositories.SingleResult[*entities.User]{Error: apperrors.ErrNotFound("user")}
				},
			},
		},
		cfg:    &config.AuthConfig{JWTSecret: "s", TokenExpiry: time.Hour},
		logger: authNewLogger(),
	}

	_, err := uc.Login(context.Background(), appdtos.LoginInput{Email: "nobody@test.com", Password: "x"})
	require.Error(t, err)
	appErr := apperrors.AsAppError(err)
	require.NotNil(t, appErr)
	assert.Equal(t, constants.ErrCodeUnauthorized, appErr.Code)
}

func TestLogin_WrongPassword(t *testing.T) {
	hash, _ := helpers.HashPassword("correct")

	uc := &authUsecaseImpl{
		repos: &authMockRepos{
			user: &authMockUserRepo{
				findByEmailFn: func(_ context.Context, _ string) repositories.SingleResult[*entities.User] {
					return repositories.SingleResult[*entities.User]{Value: &entities.User{
						ID: uuid.Must(uuid.NewV7()), TeamID: uuid.Must(uuid.NewV7()),
						PasswordHash: hash,
					}}
				},
			},
		},
		cfg:    &config.AuthConfig{JWTSecret: "s", TokenExpiry: time.Hour},
		logger: authNewLogger(),
	}

	_, err := uc.Login(context.Background(), appdtos.LoginInput{Email: "user@test.com", Password: "wrong"})
	require.Error(t, err)
	appErr := apperrors.AsAppError(err)
	require.NotNil(t, appErr)
	assert.Equal(t, constants.ErrCodeUnauthorized, appErr.Code)
}

func TestLogin_FindByEmailError(t *testing.T) {
	uc := &authUsecaseImpl{
		repos: &authMockRepos{
			user: &authMockUserRepo{
				findByEmailFn: func(_ context.Context, _ string) repositories.SingleResult[*entities.User] {
					return repositories.SingleResult[*entities.User]{Error: errors.New("db error")}
				},
			},
		},
		cfg:    &config.AuthConfig{JWTSecret: "s", TokenExpiry: time.Hour},
		logger: authNewLogger(),
	}

	_, err := uc.Login(context.Background(), appdtos.LoginInput{Email: "x@t.com", Password: "p"})
	require.Error(t, err)
	appErr := apperrors.AsAppError(err)
	require.NotNil(t, appErr)
	assert.Equal(t, constants.ErrCodeUnauthorized, appErr.Code)
}

func TestValidateToken_Success(t *testing.T) {
	userID := uuid.Must(uuid.NewV7())
	teamID := uuid.Must(uuid.NewV7())
	sessionID := uuid.Must(uuid.NewV7()).String()
	jwtSecret := "test-secret"

	sessions := map[string]string{sessionID: userID.String()}

	uc := &authUsecaseImpl{
		repos: &authMockRepos{},
		sessionRepo: &authMockSessionRepo{
			existsFn: func(_ context.Context, sid string) (bool, error) {
				_, ok := sessions[sid]
				return ok, nil
			},
		},
		cfg:    &config.AuthConfig{JWTSecret: jwtSecret, TokenExpiry: time.Hour},
		logger: authNewLogger(),
	}

	claims := entities.AuthClaims{
		UserID: userID, TeamID: teamID,
		RegisteredClaims: jwt.RegisteredClaims{
			ID: sessionID, IssuedAt: jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, _ := token.SignedString([]byte(jwtSecret))

	got, err := uc.ValidateToken(context.Background(), signed)
	require.NoError(t, err)
	assert.Equal(t, userID, got.UserID)
	assert.Equal(t, teamID, got.TeamID)
}

func TestValidateToken_Expired(t *testing.T) {
	uc := &authUsecaseImpl{
		repos:        &authMockRepos{},
		sessionRepo:  &authMockSessionRepo{},
		cfg:          &config.AuthConfig{JWTSecret: "test-secret-key", TokenExpiry: time.Hour},
		logger:       authNewLogger(),
	}

	claims := entities.AuthClaims{
		UserID: uuid.Must(uuid.NewV7()), TeamID: uuid.Must(uuid.NewV7()),
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-48 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-24 * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, _ := token.SignedString([]byte("test-secret-key"))

	_, err := uc.ValidateToken(context.Background(), signed)
	assert.Error(t, err)
}

func TestValidateToken_InvalidSignature(t *testing.T) {
	uc := &authUsecaseImpl{
		repos:        &authMockRepos{},
		sessionRepo:  &authMockSessionRepo{},
		cfg:          &config.AuthConfig{JWTSecret: "correct-secret", TokenExpiry: time.Hour},
		logger:       authNewLogger(),
	}

	claims := entities.AuthClaims{
		UserID: uuid.Must(uuid.NewV7()), TeamID: uuid.Must(uuid.NewV7()),
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt: jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, _ := token.SignedString([]byte("wrong-secret"))

	_, err := uc.ValidateToken(context.Background(), signed)
	assert.Error(t, err)
}

func TestValidateToken_Malformed(t *testing.T) {
	uc := &authUsecaseImpl{
		repos:        &authMockRepos{},
		sessionRepo:  &authMockSessionRepo{},
		cfg:          &config.AuthConfig{JWTSecret: "s", TokenExpiry: time.Hour},
		logger:       authNewLogger(),
	}

	_, err := uc.ValidateToken(context.Background(), "not-a-jwt")
	assert.Error(t, err)
}

func TestValidateToken_InvalidSigningMethod(t *testing.T) {
	uc := &authUsecaseImpl{
		repos:        &authMockRepos{},
		sessionRepo:  &authMockSessionRepo{},
		cfg:          &config.AuthConfig{JWTSecret: "s", TokenExpiry: time.Hour},
		logger:       authNewLogger(),
	}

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

func TestLogout_Success(t *testing.T) {
	sessionID := uuid.Must(uuid.NewV7()).String()
	var deletedID string

	uc := &authUsecaseImpl{
		repos: &authMockRepos{},
		sessionRepo: &authMockSessionRepo{
			deleteFn: func(_ context.Context, sid string) error {
				deletedID = sid
				return nil
			},
		},
		cfg:    &config.AuthConfig{JWTSecret: "s", TokenExpiry: time.Hour},
		logger: authNewLogger(),
	}

	err := uc.Logout(context.Background(), sessionID)
	require.NoError(t, err)
	assert.Equal(t, sessionID, deletedID)
}

func TestLogout_DeleteError(t *testing.T) {
	uc := &authUsecaseImpl{
		repos: &authMockRepos{},
		sessionRepo: &authMockSessionRepo{
			deleteFn: func(_ context.Context, _ string) error {
				return errors.New("redis connection lost")
			},
		},
		cfg:    &config.AuthConfig{JWTSecret: "s", TokenExpiry: time.Hour},
		logger: authNewLogger(),
	}

	err := uc.Logout(context.Background(), "some-session")
	assert.Error(t, err)
}

func TestValidateToken_SessionRevoked(t *testing.T) {
	jwtSecret := "test-secret"

	uc := &authUsecaseImpl{
		repos: &authMockRepos{},
		sessionRepo: &authMockSessionRepo{
			existsFn: func(_ context.Context, _ string) (bool, error) { return false, nil },
		},
		cfg:    &config.AuthConfig{JWTSecret: jwtSecret, TokenExpiry: time.Hour},
		logger: authNewLogger(),
	}

	claims := entities.AuthClaims{
		UserID: uuid.Must(uuid.NewV7()), TeamID: uuid.Must(uuid.NewV7()),
		RegisteredClaims: jwt.RegisteredClaims{
			ID: uuid.Must(uuid.NewV7()).String(),
			IssuedAt: jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, _ := token.SignedString([]byte(jwtSecret))

	_, err := uc.ValidateToken(context.Background(), signed)
	assert.Error(t, err)
}
