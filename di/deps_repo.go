package di

import (
	"database/sql"

	"github.com/margajamichaellawrence/dingoPhoneBook/internal/repository"
	"github.com/sarulabs/dingo/v4"
)

const (
	appRepo = "contact_repo"
)

func getAppRepo() []dingo.Def {
	return []dingo.Def{
		{
			Name: appRepo,
			Build: func(db interface{}) (repository.ContactRepository, error) {
				return repository.NewContactRepository(db.(*sql.DB)), nil
			},
			Params: dingo.Params{
				"0": dingo.Service("db"),
			},
		},
	}
}
