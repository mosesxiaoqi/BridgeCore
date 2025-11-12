package mysql

import (
	"eva-bridge-evm-go/internal/config"
	"eva-bridge-evm-go/internal/log"
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type mysqlData struct {
	DataWallet   *gorm.DB
	DataStarNest *gorm.DB
	DataNFT      *gorm.DB
}

var (
	MysqlService *mysqlData
)

func MysqlInit() {
	MysqlService = new(mysqlData)
	MysqlService.loadDataBase()
}

func (o *mysqlData) loadDataBase() {

	o.DataWallet = CreateDB(config.Manager.Config.Secret.Mysql.Wallet.UserName,
		config.Manager.Config.Secret.Mysql.Wallet.Password,
		config.Manager.Config.Secret.Mysql.Wallet.Host,
		config.Manager.Config.Secret.Mysql.Wallet.Port,
		config.Manager.Config.Secret.Mysql.Wallet.DataBase,
		config.Manager.Config.Secret.Mysql.Wallet.LogMode,
		config.Manager.Config.Secret.Mysql.Wallet.MaxIdleConns,
		config.Manager.Config.Secret.Mysql.Wallet.MaxOpenConns)

	o.DataStarNest = CreateDB(config.Manager.Config.Secret.Mysql.Starnest.UserName,
		config.Manager.Config.Secret.Mysql.Starnest.Password,
		config.Manager.Config.Secret.Mysql.Starnest.Host,
		config.Manager.Config.Secret.Mysql.Starnest.Port,
		config.Manager.Config.Secret.Mysql.Starnest.DataBase,
		config.Manager.Config.Secret.Mysql.Starnest.LogMode,
		config.Manager.Config.Secret.Mysql.Starnest.MaxIdleConns,
		config.Manager.Config.Secret.Mysql.Starnest.MaxOpenConns)

	o.DataNFT = CreateDB(config.Manager.Config.Secret.Mysql.NFT.UserName,
		config.Manager.Config.Secret.Mysql.NFT.Password,
		config.Manager.Config.Secret.Mysql.NFT.Host,
		config.Manager.Config.Secret.Mysql.NFT.Port,
		config.Manager.Config.Secret.Mysql.NFT.DataBase,
		config.Manager.Config.Secret.Mysql.NFT.LogMode,
		config.Manager.Config.Secret.Mysql.NFT.MaxIdleConns,
		config.Manager.Config.Secret.Mysql.NFT.MaxOpenConns)
}

func CreateDB(userName string, passWord string, host string, port uint32, dbName string, logMode bool, maxIdleConns int, maxOpenConns int) *gorm.DB {
	connStr := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=UTC",
		userName,
		passWord,
		host,
		port,
		dbName,
	)
	gConfig := &gorm.Config{}
	if logMode {
		gConfig.Logger = logger.Default.LogMode(logger.Info)
	} else {
		gConfig.Logger = logger.Default.LogMode(logger.Silent)
	}

	db, err := gorm.Open(mysql.Open(connStr), gConfig)
	if err != nil {
		panic("mysql conn fail")
	}

	sqlDB, err := db.DB()
	if err != nil {
		panic(err)
	}
	sqlDB.SetMaxIdleConns(maxIdleConns)
	sqlDB.SetMaxOpenConns(maxOpenConns)
	log.Logger.Infof("mysql conn success")
	return db
}
