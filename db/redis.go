package db

import (
	"Market/global"
	"Market/model/basicdata"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"strconv"
	"time"
)

/*type Redis struct {
	DB       int    `json:"db" yaml:"db"`      // redis的哪个数据库
	Addr     string ` json:"addr" yaml:"addr"` // 服务器地址:端口
	Password string ` json:"password" yaml:"password"`
}*/

func InitRedis() {
	client := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // no password set
		DB:       0,  // use default DB
	})
	/*pong, err := client.Ping(context.Background()).Result()
	if err != nil {
		global.GVA_LOG.Error("redis connect ping failed, err:", zap.Error(err))
	} else {*/
	/*	global.GVA_LOG.Info("redis connect ping response:", zap.String("pong", pong))*/
	global.GVA_REDIS = client
	//}
}

type RedisHelperApi struct{}

const Duration = time.Hour * 24

// 拼接得到REDIS的KEY
func (r *RedisHelperApi) GetRedisMaterialKey(Name string, Owner uint) string {
	key := Name + strconv.FormatUint(uint64(Owner), 10)
	fmt.Printf("---------------------------------------------KEY:%v", key)
	return key
}

// 从cache得到材料信息
func (r *RedisHelperApi) GetMaterialCache(c *gin.Context, Name string, Owner uint) (data basicdata.Material, err error) {
	val, err := global.GVA_REDIS.Get(c, r.GetRedisMaterialKey(Name, Owner)).Result()
	if err == redis.Nil || err != nil {
		return
	} else {
		material := basicdata.Material{}
		json.Unmarshal([]byte(val), &material)
		data = material
	}
	return
}

// 向cache保存材料
func (r *RedisHelperApi) SetMaterialCache(c *gin.Context, material basicdata.Material) error {
	key := r.GetRedisMaterialKey(material.Name, material.Owner)
	content, err := json.Marshal(material)
	if err != nil {
		fmt.Println(err)
		return err
	}
	errSet := global.GVA_REDIS.Set(c, key, content, Duration).Err()
	if errSet != nil {
		return errSet
	}
	return nil
}

// 从cache得到用户信息
func (r *RedisHelperApi) GetUserCache(c *gin.Context, Admin string) (data basicdata.RegisterUser, err error) {
	val, err := global.GVA_REDIS.Get(c, Admin).Result()
	if err == redis.Nil || err != nil {
		return
	} else {
		user := basicdata.RegisterUser{}
		json.Unmarshal([]byte(val), &user)
		data = user
	}
	return
}

// 向cache保存材料
func (r *RedisHelperApi) SetUserCache(c *gin.Context, user basicdata.RegisterUser) error {
	key := user.Admin

	content, err := json.Marshal(user)
	if err != nil {
		fmt.Println(err)
		return err
	}
	errSet := global.GVA_REDIS.Set(c, key, content, Duration).Err()
	if errSet != nil {
		return errSet
	}
	return nil
}
