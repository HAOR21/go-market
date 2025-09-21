package db

import (
	"Market/global"
	_ "github.com/jinzhu/gorm/dialects/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"log"
	"os"
	"time"
)

// 链接本地数据库
func InitMySQL() {
	//打印MYSQL语句方便纠错
	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold: time.Second,
			LogLevel:      logger.Info,
			Colorful:      true,
		},
	)
	db, err := gorm.Open(mysql.Open(global.GVA_DBCONFIG), &gorm.Config{
		Logger: newLogger,
	})
	if err != nil {
		panic("数据库链接失败")
	}
	global.GVA_DB = db

}
