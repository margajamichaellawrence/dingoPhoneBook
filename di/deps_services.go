package di

import (
	"phonebook/internal/repository"
	"phonebook/internal/service"

	"github.com/sarulabs/dingo/v4"
)

const (
	appService = "contact_service"
)

func getAppService() []dingo.Def {
	return []dingo.Def{
		{
			Name: appService,
			Build: func(repo interface{}) (service.ContactService, error) {
				return service.NewContactService(repo.(repository.ContactRepository)), nil
			},
			Params: dingo.Params{
				"0": dingo.Service("contact_repo"),
			},
		},
	}
}
