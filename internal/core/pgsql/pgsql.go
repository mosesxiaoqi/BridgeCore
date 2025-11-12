package pgsql

import (
	"eva-bridge-evm-go/internal/config"
	"eva-bridge-evm-go/internal/log"

	"github.com/go-pg/pg"
)

var PgStarnest *pg.DB
var PgAmax *pg.DB
var PgAmaxEx *pg.DB

func PgInit() {
	PgStarnest = pg.Connect(&pg.Options{
		Addr:     config.Manager.Config.Secret.PgStarnest.Host,
		User:     config.Manager.Config.Secret.PgStarnest.UserName,
		Password: config.Manager.Config.Secret.PgStarnest.Password,
		Database: config.Manager.Config.Secret.PgStarnest.DataBase,
	})

	PgAmax = pg.Connect(&pg.Options{
		Addr:     config.Manager.Config.Secret.PgAmax.Host,
		User:     config.Manager.Config.Secret.PgAmax.UserName,
		Password: config.Manager.Config.Secret.PgAmax.Password,
		Database: config.Manager.Config.Secret.PgAmax.DataBase,
	})

	PgAmaxEx = pg.Connect(&pg.Options{
		Addr:     config.Manager.Config.Secret.PgAmaxEx.Host,
		User:     config.Manager.Config.Secret.PgAmaxEx.UserName,
		Password: config.Manager.Config.Secret.PgAmaxEx.Password,
		Database: config.Manager.Config.Secret.PgAmaxEx.DataBase,
	})

	log.Logger.Infof("pgsql connected successfull, pg-starnest: %s, pg-amax: %s, pg-amax-explorer",
		config.Manager.Config.Secret.PgStarnest.DataBase, config.Manager.Config.Secret.PgAmax.DataBase)
}
