package basicdata

import (
	"Market/api"
	"github.com/gin-gonic/gin"
)

type MaterialRouter struct {
}

func (s *MaterialRouter) InitMaterialRouter(Router *gin.RouterGroup) {
	//相当于两层GROUP叠加，传参是一个GROUP，下面的又是叠加以后的GROUP
	marterialRouter := Router.Group("material")
	var marterialApi = api.ApiGroupApp.BasicdataGroup.MaterialApi
	//书写规范
	{
		//注册路由
		marterialRouter.POST("/AddMaterial", marterialApi.AddMaterial)
		marterialRouter.GET("/SelectMaterial", marterialApi.SelectMaterial)
		marterialRouter.POST("/UseMaterial", marterialApi.UseMaterial)

	}

}
