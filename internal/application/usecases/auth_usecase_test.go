package usecases

import (
	"context"
	"testing"
	"time"

	"github.com/gofrs/uuid"
	"github.com/golang-jwt/jwt/v5"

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
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Name != "Bagas" || out.Email != "bagas@test.com" {
		t.Errorf("fields mismatch: %+v", out)
	}
	if out.TeamID != teamID {
		t.Error("TeamID mismatch")
	}
	if out.ID == uuid.Nil {
		t.Error("ID should not be nil")
	}
}

func TestRegister_TeamNotFound(t *testing.T) {
	uc, _, _ := setupAuthUsecase()
	ctx := context.Background()

	_, err := uc.Register(ctx, appdtos.RegisterInput{
		TeamID: uuid.Must(uuid.NewV7()), Name: "X", Email: "x@t.com", Password: "secret123",
	})
	if err == nil {
		t.Error("should fail when team does not exist")
	}
	appErr := apperrors.AsAppError(err)
	if appErr == nil || appErr.Code != constants.ErrCodeBadRequest {
		t.Errorf("expected BAD_REQUEST, got %v", err)
	}
}

func TestLogin_Success(t *testing.T) {
	uc, userRepo, _ := setupAuthUsecase()
	ctx := context.Background()

	user := seedUser(userRepo, "login@test.com", "mypassword")

	out, err := uc.Login(ctx, appdtos.LoginInput{Email: "login@test.com", Password: "mypassword"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.AccessToken == "" {
		t.Error("AccessToken should not be empty")
	}
	if out.TokenType != "Bearer" {
		t.Errorf("TokenType = %q, want Bearer", out.TokenType)
	}
	if out.ExpiresIn != int64((24 * time.Hour).Seconds()) {
		t.Errorf("ExpiresIn = %d, want %d", out.ExpiresIn, int64((24*time.Hour).Seconds()))
	}
	if out.UserID != user.ID || out.TeamID != user.TeamID {
		t.Error("IDs mismatch")
	}
}

func TestLogin_WrongEmail(t *testing.T) {
	uc, _, _ := setupAuthUsecase()
	ctx := context.Background()

	_, err := uc.Login(ctx, appdtos.LoginInput{Email: "nobody@test.com", Password: "x"})
	if err == nil {
		t.Error("should fail for non-existent email")
	}
	appErr := apperrors.AsAppError(err)
	if appErr == nil || appErr.Code != constants.ErrCodeUnauthorized {
		t.Errorf("expected UNAUTHORIZED, got %v", err)
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	uc, userRepo, _ := setupAuthUsecase()
	ctx := context.Background()

	seedUser(userRepo, "user@test.com", "correct")

	_, err := uc.Login(ctx, appdtos.LoginInput{Email: "user@test.com", Password: "wrong"})
	if err == nil {
		t.Error("should fail for wrong password")
	}
	appErr := apperrors.AsAppError(err)
	if appErr == nil || appErr.Code != constants.ErrCodeUnauthorized {
		t.Errorf("expected UNAUTHORIZED, got %v", err)
	}
}

func TestValidateToken_Success(t *testing.T) {
	uc, userRepo, _ := setupAuthUsecase()
	ctx := context.Background()

	user := seedUser(userRepo, "valid@test.com", "pass1234")

	loginOut, err := uc.Login(ctx, appdtos.LoginInput{Email: "valid@test.com", Password: "pass1234"})
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}

	claims, err := uc.ValidateToken(ctx, loginOut.AccessToken)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if claims.UserID != user.ID {
		t.Errorf("UserID = %v, want %v", claims.UserID, user.ID)
	}
	if claims.TeamID != user.TeamID {
		t.Errorf("TeamID = %v, want %v", claims.TeamID, user.TeamID)
	}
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
	if err == nil {
		t.Error("should fail for expired token")
	}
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
	if err == nil {
		t.Error("should fail for wrong signing key")
	}
}

func TestValidateToken_Malformed(t *testing.T) {
	uc, _, _ := setupAuthUsecase()

	_, err := uc.ValidateToken(context.Background(), "not-a-jwt")
	if err == nil {
		t.Error("should fail for malformed token")
	}
}

func TestValidateToken_RoundTrip_LoginToClaims(t *testing.T) {
	uc, userRepo, _ := setupAuthUsecase()
	ctx := context.Background()

	user := seedUser(userRepo, "roundtrip@test.com", "pass1234")

	loginOut, _ := uc.Login(ctx, appdtos.LoginInput{Email: "roundtrip@test.com", Password: "pass1234"})
	claims, _ := uc.ValidateToken(ctx, loginOut.AccessToken)

	if claims.UserID != user.ID || claims.TeamID != user.TeamID {
		t.Error("round-trip claims mismatch")
	}
}
