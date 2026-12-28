package v1

import (
	"github.com/cloudwego/hertz/pkg/route"
	"github.com/gjing1st/hertz-admin/internal/apiserver/controller"
	"github.com/gjing1st/hertz-admin/internal/apiserver/rbac"
	"github.com/gjing1st/hertz-admin/internal/pkg/middleware"
)

func initLoginRouter(public *route.RouterGroup) {
	r := public.Group("", middleware.LoginRequired())
	initSys(r)
	r.POST("logout", userController.Logout)
	get := func(path, key string, fn controller.Read) {
		r.GET(path, middleware.Permission(key), controller.Query(fn))
	}
	write := func(method, path, key string, fn controller.Write) {
		r.Handle(method, path, middleware.Permission(key), controller.Mutation(key, fn))
	}
	get("me", "", controller.Current)
	get("me/menus", "", controller.Navigation)
	write("PUT", "me/password", "", controller.ChangePassword)

	get("users", rbac.UserRead, controller.Users)
	get("users/:id", rbac.UserRead, controller.UserDetail)
	write("POST", "users", rbac.UserCreate, controller.CreateUser)
	write("PUT", "users/:id", rbac.UserUpdate, controller.UpdateUser)
	write("DELETE", "users/:id", rbac.UserDelete, controller.DeleteUser)
	write("PUT", "users/:id/password", rbac.UserReset, controller.ResetPassword)

	get("permissions", rbac.RoleRead, controller.Permissions)
	get("roles", rbac.RoleRead, controller.Roles)
	write("POST", "roles", rbac.RoleWrite, controller.CreateRole)
	write("PUT", "roles/:id", rbac.RoleWrite, controller.UpdateRole)
	write("DELETE", "roles/:id", rbac.RoleWrite, controller.DeleteRole)

	get("menus", rbac.MenuRead, controller.Menus)
	write("POST", "menus", rbac.MenuWrite, controller.CreateMenu)
	write("PUT", "menus/:id", rbac.MenuWrite, controller.UpdateMenu)
	write("DELETE", "menus/:id", rbac.MenuWrite, controller.DeleteMenu)
}
