package v1

import (
	"github.com/cloudwego/hertz/pkg/route"
	"github.com/gjing1st/hertz-admin/internal/apiserver/controller"
)

var userController = controller.NewUserController()

func initUser(r *route.RouterGroup) {

	api := r.Group("user")
	api.POST("login", userController.Login)
	api.POST("register", userController.Register)

}
