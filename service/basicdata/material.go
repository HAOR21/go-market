package basicdata

import (
	"Market/global"
	"Market/model/basicdata"
	"gorm.io/gorm"
)

type materialService struct {
}

// 查询材料
func (s *materialService) SelectMaterial(name string, owner uint) (data basicdata.Material, err error) {
	err = global.GVA_DB.Where("Name=? AND Owner=?", name, owner).First(&data).Error
	return
}
func (s *materialService) CreateMaterial(material basicdata.Material) (err error) {
	err = global.GVA_DB.Create(&material).Error
	return
}

// 此处传入的结构体Used应该为空，NUM用于计算
func (s *materialService) AddMaterial(material basicdata.Material) (err error) {
	err = global.GVA_DB.Model(&material).Where("Name=? AND Owner=?", material.Name, material.Owner).Update("num", gorm.Expr("num+?", material.Num)).Error
	return
}

// 此处传入的结构体NUM应该为空，Used用于计算
func (s *materialService) UseMaterial(material basicdata.Material) (err error) {
	err = global.GVA_DB.Model(&material).Where("Name=? AND Owner=?", material.Name, material.Owner).Update("num", gorm.Expr("num-?", material.Used)).Error
	err = global.GVA_DB.Model(&material).Where("Name=? AND Owner=?", material.Name, material.Owner).Update("used", gorm.Expr("used+?", material.Used)).Error
	return
}
