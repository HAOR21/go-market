package main

import (
	"Market/Init"
	"Market/db"
	"Market/global"
)

func main() {
	db.InitMySQL()
	db.InitRedis()
	Init.LOGINIT()
	_ = Init.Routers()

	global.GVA_LOG.Info("创建材料成功")
}
