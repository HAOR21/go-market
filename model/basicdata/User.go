package basicdata

import "Market/global"

type User struct {
	global.GVA_MODEL
	Admin    string `json:"admin" gorm:"column:admin;comment:账号"`
	Password string `json:"password" gorm:"column:password;comment:密码"`
	Name     string `json:"name" gorm:"column:name;comment:名称"`
}

func (User) Table_Name() string {
	return "user"
}

type LoginUser struct {
	Admin    string
	Password string
}
type RegisterUser struct {
	Admin    string
	Password string
	Name     string
}
