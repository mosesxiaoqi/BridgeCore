package pgsql

import (
	"eva-bridge-evm-go/internal/config"
	"eva-bridge-evm-go/internal/log"
	"fmt"
	_ "github.com/go-pg/pg"
	"strings"

	_ "database/sql"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq" // PostgreSQL驱动
)

var PgAmaxDB *sqlx.DB

func PgInitDB() {

	split := strings.Split(config.Manager.Config.Secret.PgAmax.Host, ":")
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		split[0], split[1], config.Manager.Config.Secret.PgAmax.UserName, config.Manager.Config.Secret.PgAmax.Password, config.Manager.Config.Secret.PgAmax.DataBase, "disable")

	PgAmaxDB, _ = sqlx.Connect("postgres", connStr)

	// 配置连接池
	PgAmaxDB.SetMaxOpenConns(25)
	PgAmaxDB.SetMaxIdleConns(5)
	PgAmaxDB.SetConnMaxLifetime(300)

	log.Logger.Infof("pgsql connected successfull, pg-amaxDB: %s",
		config.Manager.Config.Secret.PgAmax.DataBase)
}
