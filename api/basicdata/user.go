package basicdata

import (
	"Market/global"
	"Market/model/basicdata"
	"Market/model/response"
	"Market/service"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type UserApi struct {
}

var userservice = service.ServiceGroupApp.BasicdataServiceGroup.Userservice

func (userApi *UserApi) Login(c *gin.Context) {
	var loginuser basicdata.LoginUser
	_ = c.ShouldBindJSON(&loginuser)
	var admin = loginuser.Admin
	if data, err := GetUserCache(c, admin); err == nil || err != redis.Nil {
		//找到了
		if err = bcrypt.CompareHashAndPassword([]byte(data.Password), []byte(loginuser.Password)); err != nil {
			global.GVA_LOG.Error("密码错误!--redis", zap.Error(err))
			response.FailWithMessage("登录失败（密码错误）--redis", c)
		} else {
			response.OkWithMessage("登录成功！--redis", c)
		}
	} else { //Redis 没找到
		if user2, err := userservice.FindUserByadmin(admin); err != nil {
			global.GVA_LOG.Error("此用户未注册！!", zap.Error(err))
			response.FailWithMessage("登录失败（未注册）", c)
		} else {
			if err = bcrypt.CompareHashAndPassword([]byte(user2.Password), []byte(loginuser.Password)); err != nil {
				global.GVA_LOG.Error("密码错误!", zap.Error(err))
				response.FailWithMessage("登录失败（密码错误）", c)
			} else {
				//在REDIS里补充
				var user basicdata.RegisterUser
				user.Admin = loginuser.Admin
				hash, _ := bcrypt.GenerateFromPassword([]byte(loginuser.Password), bcrypt.DefaultCost) //加密处理
				user.Password = string(hash)
				SetUserCache(c, user)
				response.OkWithMessage("登录成功！", c)
			}

		}
	}
}
func (userApi *UserApi) Register(c *gin.Context) {
	var registeruser basicdata.RegisterUser
	_ = c.ShouldBindJSON(&registeruser)
	hash, _ := bcrypt.GenerateFromPassword([]byte(registeruser.Password), bcrypt.DefaultCost) //加密处理
	//在REDIS中存储
	registeruser.Password = string(hash)
	if err := SetUserCache(c, registeruser); err != nil {
		response.FailWithMessage("Redis 存储失败-用户", c)
		global.GVA_LOG.Error("Redis 存储失败-用户")
	}

	user := &basicdata.User{
		Admin:    registeruser.Admin,
		Password: string(hash),
		Name:     registeruser.Name,
	}
	if err := userservice.Register(user); err != nil {
		global.GVA_LOG.Error("此用户注册失败！!", zap.Error(err))
		response.FailWithMessage("注册失败", c)
	} else {
		response.OkWithMessage("注册成功！", c)
	}
	/*verify := utils.Rules{
		"ID": {utils.NotEmpty()},
	}
	if err := utils.Verify(user, verify); err != nil {
		//这行出问题：global.GVA_LOG.Error("1", zap.Error(err))
		response.FailWithMessage(err.Error(), c)
		return
	}*/
}
