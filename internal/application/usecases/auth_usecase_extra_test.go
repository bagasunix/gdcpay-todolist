package usecases

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/gofrs/uuid"
	"github.com/golang-jwt/jwt/v5"

	appdtos "gdcpay-todolist/internal/application/dtos"
	"gdcpay-todolist/internal/domains/entities"
	"gdcpay-todolist/internal/domains/repositories"
	"gdcpay-todolist/internal/infrastructure/config"
	"gdcpay-todolist/shared/constants"
	apperrors "gdcpay-todolist/shared/errors"
)

type errorUserRepo struct {
	*mockUserRepo
	createErr error
	findErr   error
}

func (r *errorUserRepo) Create(ctx context.Context, user *entities.User) error {
	if r.createErr != nil {
		return r.createErr
	}
	return r.mockUserRepo.Create(ctx, user)
}

func (r *errorUserRepo) FindByEmail(ctx context.Context, email string) repositories.SingleResult[*entities.User] {
	if r.findErr != nil {
		return repositories.SingleResult[*entities.User]{Error: r.findErr}
	}
	return r.mockUserRepo.FindByEmail(ctx, email)
}

func TestRegister_CreateUserError(t *testing.T) {
	userRepo := &errorUserRepo{mockUserRepo: newMockUserRepo(), createErr: errors.New("duplicate email")}
	teamRepo := newMockTeamRepo()

	teamID := uuid.Must(uuid.NewV7())
	teamRepo.teams[teamID] = &entities.Team{ID: teamID, Name: "T"}

	repos := &mockRepos{user: userRepo, team: teamRepo}
	cfg := &config.AuthConfig{JWTSecret: "s", TokenExpiry: time.Hour}
	uc := &authUsecaseImpl{repos: repos, cfg: cfg, logger: newLogger()}

	_, err := uc.Register(context.Background(), appdtos.RegisterInput{
		TeamID: teamID, Name: "X", Email: "x@t.com", Password: "secret123",
	})
	if err == nil {
		t.Error("should fail when user create fails")
	}
}

func TestLogin_FindByEmailError(t *testing.T) {
	userRepo := &errorUserRepo{mockUserRepo: newMockUserRepo(), findErr: errors.New("db error")}

	repos := &mockRepos{user: userRepo, team: newMockTeamRepo()}
	cfg := &config.AuthConfig{JWTSecret: "s", TokenExpiry: time.Hour}
	uc := &authUsecaseImpl{repos: repos, cfg: cfg, logger: newLogger()}

	_, err := uc.Login(context.Background(), appdtos.LoginInput{Email: "x@t.com", Password: "p"})
	if err == nil {
		t.Error("should fail when FindByEmail errors")
	}
	appErr := apperrors.AsAppError(err)
	if appErr == nil || appErr.Code != constants.ErrCodeUnauthorized {
		t.Errorf("expected UNAUTHORIZED, got %v", err)
	}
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
	if err == nil {
		t.Error("should fail for none signing method")
	}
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

	if err := sessionRepo.Save(context.Background(), sessionID, userID.String(), time.Hour); err != nil {
		t.Fatalf("failed to seed session: %v", err)
	}

	got, err := uc.ValidateToken(context.Background(), signed)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.UserID != userID || got.TeamID != teamID {
		t.Error("claims mismatch")
	}
}
