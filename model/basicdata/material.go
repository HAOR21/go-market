package basicdata

import "Market/global"

type Material struct {
	global.GVA_MODEL
	Name  string `json:"nameame" gorm:"column:name;comment:名称"`
	Price uint   `json:"price" gorm:"column:price;comment:价格/吨"`
	Type  string `json:"type" gorm:"column:type;comment:类型"`
	Num   uint   `json:"num" gorm:"column:num;comment:数量(吨)"`
	Used  uint   `json:"used" gorm:"column:used;comment:消耗数量(吨)"`
	Owner uint   `json:"owner"gorm:"column:owner;comment:拥有者ID" `
}

func (Material) Table_Name() string {
	return "My_Material"
}

type Material_add struct {
	Name  string `json:"name"`
	Price uint   `json:"price" `
	Type  string `json:"type"`
	Num   uint   `json:"num"`
	Owner uint   `json:"owner" `
}
type SelectMat struct {
	Name  string `json:"name"`
	Owner uint   `json:"owner" `
}
type Material_use struct {
	Name  string `json:"name"`
	Used  uint   `json:"used"`
	Owner uint   `json:"owner" `
}
