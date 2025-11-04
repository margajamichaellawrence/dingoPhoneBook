package di

import (
	"database/sql"
	"log"

	_ "github.com/go-sql-driver/mysql" // import MySQL driver
	"github.com/sarulabs/dingo/v4"
)

const dbService = "db"

func getAppDB() []dingo.Def {
	return []dingo.Def{
		{
			Name: dbService,
			Build: func() (*sql.DB, error) {
				// 👇 DSN format: username:password@tcp(host:port)/dbname?parseTime=true
				dsn := "phoneuser:phonepass@tcp(127.0.0.1:3306)/phonebook?parseTime=true"

				db, err := sql.Open("mysql", dsn)
				if err != nil {
					log.Println("failed to connect to MySQL:", err)
					return nil, err
				}

				// check connection
				if err := db.Ping(); err != nil {
					log.Println("failed to ping MySQL:", err)
					return nil, err
				}

				log.Println("Connected to MySQL successfully!")
				return db, nil
			},
		},
	}
}
