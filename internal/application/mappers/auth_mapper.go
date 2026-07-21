package mappers

import (
	"time"

	"github.com/gofrs/uuid"

	"gdcpay-todolist/internal/adapters/inbounds/http/dtos/requests"
	"gdcpay-todolist/internal/adapters/inbounds/http/dtos/responses"
	appdtos "gdcpay-todolist/internal/application/dtos"
	"gdcpay-todolist/internal/domains/entities"
	apperrors "gdcpay-todolist/shared/errors"
)

func ToRegisterInput(req requests.RegisterRequest) (appdtos.RegisterInput, error) {
	teamID, err := uuid.FromString(req.TeamID)
	if err != nil {
		return appdtos.RegisterInput{}, apperrors.ErrBadRequest("invalid team_id")
	}
	return appdtos.RegisterInput{TeamID: teamID, Name: req.Name, Email: req.Email, Password: req.Password}, nil
}

func ToLoginInput(req requests.LoginRequest) appdtos.LoginInput {
	return appdtos.LoginInput{Email: req.Email, Password: req.Password}
}

func ToRegisterOutput(user *entities.User) appdtos.RegisterOutput {
	return appdtos.RegisterOutput{ID: user.ID, TeamID: user.TeamID, Name: user.Name, Email: user.Email}
}

func ToLoginOutput(accessToken string, tokenExpiry time.Duration, user *entities.User) appdtos.LoginOutput {
	return appdtos.LoginOutput{
		AccessToken: accessToken, TokenType: "Bearer", ExpiresIn: int64(tokenExpiry.Seconds()),
		UserID: user.ID, TeamID: user.TeamID,
	}
}

func ToRegisterResponse(output appdtos.RegisterOutput) responses.RegisterResponse {
	return responses.RegisterResponse{
		ID: output.ID.String(), TeamID: output.TeamID.String(), Name: output.Name, Email: output.Email,
	}
}

func ToLoginResponse(output appdtos.LoginOutput) responses.LoginResponse {
	return responses.LoginResponse{
		AccessToken: output.AccessToken, TokenType: output.TokenType, ExpiresIn: output.ExpiresIn,
	}
}
