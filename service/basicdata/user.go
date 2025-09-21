package basicdata

import (
	"Market/global"
	"Market/model/basicdata"
)

type UserService struct {
}

func (userService *UserService) FindUserByadmin(admin string) (user basicdata.User, err error) {
	err = global.GVA_DB.Where("admin = ?", admin).Find(&user).Error
	return user, err
}
func (userService *UserService) Register(user *basicdata.User) (err error) {
	err = global.GVA_DB.Create(&user).Error
	return err
}
