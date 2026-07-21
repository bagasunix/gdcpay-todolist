package postgresql

import (
	"gorm.io/gorm"

	"gdcpay-todolist/internal/domains/repositories"
)

type Repositories interface {
	GetUser() repositories.UserRepository
	GetTeam() repositories.TeamRepository
	GetTask() repositories.TaskRepository
	GetTaskLog() repositories.TaskLogRepository
	GetTxManager() repositories.TxManager
}

type repo struct {
	User    repositories.UserRepository
	Team    repositories.TeamRepository
	Task    repositories.TaskRepository
	TaskLog repositories.TaskLogRepository
	Tx      repositories.TxManager
}

func (r *repo) GetUser() repositories.UserRepository     { return r.User }
func (r *repo) GetTeam() repositories.TeamRepository     { return r.Team }
func (r *repo) GetTask() repositories.TaskRepository     { return r.Task }
func (r *repo) GetTaskLog() repositories.TaskLogRepository { return r.TaskLog }
func (r *repo) GetTxManager() repositories.TxManager     { return r.Tx }

func NewRepositoriesPostgres(db *gorm.DB) Repositories {
	return &repo{
		User:    NewUserRepository(db),
		Team:    NewTeamRepository(db),
		Task:    NewTaskRepository(db),
		TaskLog: NewTaskLogRepository(db),
		Tx:      NewTxManager(db),
	}
}
