package mappers

import (
	"time"

	appdtos "gdcpay-todolist/internal/applications/dtos"
	"gdcpay-todolist/internal/domains/entities"
)

func ToRegisterOutput(user *entities.User) appdtos.RegisterOutput {
	return appdtos.RegisterOutput{ID: user.ID, TeamID: user.TeamID, Name: user.Name, Email: user.Email}
}

func ToLoginOutput(accessToken string, tokenExpiry time.Duration, user *entities.User) appdtos.LoginOutput {
	return appdtos.LoginOutput{
		AccessToken: accessToken, TokenType: "Bearer", ExpiresIn: int64(tokenExpiry.Seconds()),
		UserID: user.ID, TeamID: user.TeamID,
	}
}
