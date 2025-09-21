package basicdata

import (
	"Market/global"
	"Market/model/basicdata"
	"Market/model/response"
	"Market/service"
	"fmt"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type MaterialApi struct {
}

var materialApi = service.ServiceGroupApp.BasicdataServiceGroup.MaterialService

func (s *MaterialApi) AddMaterial(c *gin.Context) {
	var material_add basicdata.Material_add
	_ = c.ShouldBindJSON(&material_add)
	materal := basicdata.Material{
		Name:  material_add.Name,
		Price: material_add.Price,
		Type:  material_add.Type,
		Num:   material_add.Num,
		Owner: material_add.Owner,
	}
	if data, err := GetMaterialCache(c, material_add.Name, material_add.Owner); err != nil {
		//REDIS没找到
		if _, err := materialApi.SelectMaterial(materal.Name, material_add.Owner); err != nil {
			if err := materialApi.CreateMaterial(materal); err != nil {
				global.GVA_LOG.Error("创建材料失败", zap.Error(err))
				response.FailWithMessage("创建材料失败", c)
			} else {
				//在REDIS中存储
				SetMaterialCache(c, materal) //REDIS里的CREATE,UPDATE,ID，DELETE暂时都为空
				response.OkWithMessage("创建材料成功", c)
				global.GVA_LOG.Info("创建材料成功")
			}
		} else {
			/*response.OkWithDetailed(data, "查询成功", c)*/
			if err := materialApi.AddMaterial(materal); err != nil {
				global.GVA_LOG.Error("更新材料价格失败", zap.Error(err))
				response.FailWithMessage("更新材料价格失败", c)
			} else {
				SetMaterialCache(c, materal) //REDIS里的CREATE,UPDATE,ID，DELETE暂时都为空
				response.OkWithMessage("更新材料价格成功", c)
			}
		}
	} else { //如果REDIS找到了
		fmt.Printf("*************************************************redis:%v", data)
		/*response.OkWithDetailed(data, "查询成功", c)*/
		if err := materialApi.AddMaterial(materal); err != nil {
			global.GVA_LOG.Error("更新材料价格失败", zap.Error(err))
			response.FailWithMessage("更新材料价格失败", c)
		} else {
			SetMaterialCache(c, materal)
			response.OkWithMessage("更新材料价格成功", c)
		}
	}

}
func (s *MaterialApi) UseMaterial(c *gin.Context) {
	var material_use basicdata.Material_use
	_ = c.ShouldBindJSON(&material_use)
	materal := basicdata.Material{
		Name:  material_use.Name,
		Used:  material_use.Used,
		Owner: material_use.Owner,
	}
	fmt.Println(materal)
	if data, err := materialApi.SelectMaterial(materal.Name, materal.Owner); err != nil {
		global.GVA_LOG.Error("无该材料的购买记录", zap.Error(err))
		response.FailWithMessage("无该材料的购买记录", c)
	} else {
		if data.Num < materal.Used {
			global.GVA_LOG.Error("剩余材料不足", zap.Error(err))
			response.FailWithMessage("剩余材料不足", c)
		} else {
			/*response.OkWithDetailed(data, "查询成功", c)*/
			if err := materialApi.UseMaterial(materal); err != nil {
				global.GVA_LOG.Error("更新材料数量失败", zap.Error(err))
				response.FailWithMessage("更新材料数量失败", c)
			} else {
				SetMaterialCache(c, materal) //REDIS里的CREATE,UPDATE,ID，DELETE暂时都为空
				response.OkWithMessage("更新材料数量成功", c)
			}
		}

	}

}
func (s *MaterialApi) SelectMaterial(c *gin.Context) {

	/*	if data, err := materialApi.SelectMaterial(normal.Name); err != nil {
			global.GVA_LOG.Error("查询材料失败", zap.Error(err))
			response.FailWithMessage("查询材料失败", c)
		} else {
			response.OkWithDetailed(data, "查询成功", c)
		}
	*/
}

/*func (s *MaterialApi) SelectMaterialWithName(name string, c *gin.Context) (err error) {
	var data basicdata.Material
	if data, err = materialApi.SelectMaterial(name); err != nil {
		global.GVA_LOG.Error("查询材料失败", zap.Error(err))
		response.OkWithDetailed(data, "查询成功", c)
	} else {
		response.OkWithDetailed(data, "查询成功", c)
	}
	return
}*/
