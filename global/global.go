package global

import (
	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

var (
	GVA_DB       *gorm.DB
	GVA_DBCONFIG = "root:13330644980KULI@(localhost)/Market?charset=utf8mb4&parseTime=True&loc=Local"
	GVA_LOG      *zap.Logger
	GVA_REDIS    *redis.Client
)
