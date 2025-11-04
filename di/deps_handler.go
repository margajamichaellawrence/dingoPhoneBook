package di

import (
	"phonebook/internal/api"
	"phonebook/internal/service"

	"github.com/sarulabs/dingo/v4"
)

const (
	appHandler = "contact_handler"
)

func getAppHandler() []dingo.Def {
	return []dingo.Def{
		{
			Name: appHandler,
			Build: func(s interface{}) (*api.ContactHandler, error) {
				return api.NewContactHandler(s.(service.ContactService)), nil
			},
			Params: dingo.Params{
				"0": dingo.Service("contact_service"),
			},
		},
	}
}
