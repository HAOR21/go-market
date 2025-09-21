package basicdata

import (
	"Market/api"
	"github.com/gin-gonic/gin"
)

type UserRouter struct {
}

// 初始化路由信息
func (s *UserRouter) InitUserRouter(Router *gin.RouterGroup) {
	//相当于两层GROUP叠加，传参是一个GROUP，下面的又是叠加以后的GROUP
	userRouter := Router.Group("user")
	var userApi = api.ApiGroupApp.BasicdataGroup.UserApi
	//书写规范
	{
		//注册路由
		userRouter.POST("/login", userApi.Login)
		userRouter.POST("/register", userApi.Register)

	}

}
