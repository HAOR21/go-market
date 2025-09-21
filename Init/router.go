package Init

import (
	"Market/middle"
	"Market/router"
	"github.com/gin-gonic/gin"
)

func Routers() *gin.Engine {
	Router := gin.Default()
	basicGroup := Router.Group("")
	basicGroup.Use(middle.CostTime())
	basicRouterGroup := router.BackStageApp.Basicdata
	//注册用户相关API
	{
		userRouter := basicRouterGroup.UserRouter

		{
			userRouter.InitUserRouter(basicGroup)
		}
	}
	//注册材料相关API
	{
		materialRouter := basicRouterGroup.MaterialRouter
		materialRouter.InitMaterialRouter(basicGroup)
	}

	//我们添加一个用户名为admin,密码是123456的账户，用于HTTP 基本认证。现在我们运行启动，访问http://localhost:8080/，这时候只有我们输入正确的用户名和密码，才能看到首页
	/*Router.Use(gin.BasicAuth(gin.Accounts{
		"admin": "123456",
	}))
	Router.GET("/", func(c *gin.Context) {
		c.JSON(200, "首页")
	})*/
	Router.Run(":8080")
	return Router
}
