package middle

import (
	"Market/db"
	"Market/global"
	"Market/model/basicdata"
	"Market/model/response"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"time"
)

// 统计每次请求的执行时间
func CostTime() gin.HandlerFunc {
	return func(c *gin.Context) {
		//请求前获取当前时间
		nowTime := time.Now()
		//请求处理
		//执行后续中间件请求处理的意思（含没有执行的中间件和我们定义的GET方法处理）,也就是在c.Next方法前后分别记录时间，就可以得出耗时
		c.Next()
		//处理后获取消耗时间
		costTime := time.Since(nowTime)
		url := c.Request.URL.String()
		fmt.Printf("the request URL %s cost %v\n", url, costTime)
	}
}
func RedisFind() gin.HandlerFunc {
	return func(context *gin.Context) {
		var material *basicdata.SelectMat
		if err := context.ShouldBindJSON(material); err != nil {
			global.GVA_LOG.Error("SelectMat数据序列化失败")
			response.FailWithMessage("SelectMat数据序列化失败", context)
		} else {
			if data, errr := db.RedisHelperApi.GetMaterialCache(db.RedisHelperApi{}, context, material.Name, material.Owner); errr != nil || errr == redis.Nil {
				global.GVA_LOG.Error("redis未命中")
				context.Set("data", material)
				context.Next()
				//todo 如何在这里将后续查询MYSQL的数据获取到并且存入redis?
				if DATA, errrr := context.Get("selectdata"); errrr {
					X := db.RedisHelperApi{}
					X.SetMaterialCache(context, DATA)
				}
			} else {
				global.GVA_LOG.Info("redis命中SelectMat数据")
				response.OkWithData(data, context)
				context.Abort()
			}
		}
	}
}
