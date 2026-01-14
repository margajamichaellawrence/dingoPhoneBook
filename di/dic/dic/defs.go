package dic

import (
	"errors"

	"github.com/sarulabs/di/v2"
	"github.com/sarulabs/dingo/v4"

	sql "database/sql"

	api "github.com/margajamichaellawrence/dingoPhoneBook/internal/api"
	repository "github.com/margajamichaellawrence/dingoPhoneBook/internal/repository"
	service "github.com/margajamichaellawrence/dingoPhoneBook/internal/service"
)

func getDiDefs(provider dingo.Provider) []di.Def {
	return []di.Def{
		{
			Name:  "contact_handler",
			Scope: "",
			Build: func(ctn di.Container) (interface{}, error) {
				d, err := provider.Get("contact_handler")
				if err != nil {
					var eo *api.ContactHandler
					return eo, err
				}
				pi0, err := ctn.SafeGet("contact_service")
				if err != nil {
					var eo *api.ContactHandler
					return eo, err
				}
				p0, ok := pi0.(interface{})
				if !ok {
					var eo *api.ContactHandler
					return eo, errors.New("could not cast parameter 0 to interface{}")
				}
				b, ok := d.Build.(func(interface{}) (*api.ContactHandler, error))
				if !ok {
					var eo *api.ContactHandler
					return eo, errors.New("could not cast build function to func(interface{}) (*api.ContactHandler, error)")
				}
				return b(p0)
			},
			Unshared: false,
		},
		{
			Name:  "contact_repo",
			Scope: "",
			Build: func(ctn di.Container) (interface{}, error) {
				d, err := provider.Get("contact_repo")
				if err != nil {
					var eo repository.ContactRepository
					return eo, err
				}
				pi0, err := ctn.SafeGet("db")
				if err != nil {
					var eo repository.ContactRepository
					return eo, err
				}
				p0, ok := pi0.(interface{})
				if !ok {
					var eo repository.ContactRepository
					return eo, errors.New("could not cast parameter 0 to interface{}")
				}
				b, ok := d.Build.(func(interface{}) (repository.ContactRepository, error))
				if !ok {
					var eo repository.ContactRepository
					return eo, errors.New("could not cast build function to func(interface{}) (repository.ContactRepository, error)")
				}
				return b(p0)
			},
			Unshared: false,
		},
		{
			Name:  "contact_service",
			Scope: "",
			Build: func(ctn di.Container) (interface{}, error) {
				d, err := provider.Get("contact_service")
				if err != nil {
					var eo service.ContactService
					return eo, err
				}
				pi0, err := ctn.SafeGet("contact_repo")
				if err != nil {
					var eo service.ContactService
					return eo, err
				}
				p0, ok := pi0.(interface{})
				if !ok {
					var eo service.ContactService
					return eo, errors.New("could not cast parameter 0 to interface{}")
				}
				b, ok := d.Build.(func(interface{}) (service.ContactService, error))
				if !ok {
					var eo service.ContactService
					return eo, errors.New("could not cast build function to func(interface{}) (service.ContactService, error)")
				}
				return b(p0)
			},
			Unshared: false,
		},
		{
			Name:  "db",
			Scope: "",
			Build: func(ctn di.Container) (interface{}, error) {
				d, err := provider.Get("db")
				if err != nil {
					var eo *sql.DB
					return eo, err
				}
				b, ok := d.Build.(func() (*sql.DB, error))
				if !ok {
					var eo *sql.DB
					return eo, errors.New("could not cast build function to func() (*sql.DB, error)")
				}
				return b()
			},
			Unshared: false,
		},
	}
}
