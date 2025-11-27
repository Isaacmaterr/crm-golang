package databases

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/Isaacmaterr/crm-golang/internal/config"
	_ "github.com/go-sql-driver/mysql"
	"go.uber.org/fx"
)

func NewDatabaseMysql(config *config.Config, lc fx.Lifecycle) *sql.DB {

	connection := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8", config.DbUser, config.DbPass, config.DbHost, config.DbPort, config.DbDatabase)
	db, err := sql.Open("mysql", connection)

	if err != nil {
		return nil
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)

	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil
	}

	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			fmt.Println("Fechando conexão com o banco de dados...")
			return db.Close()
		},
	})

	return db

}
