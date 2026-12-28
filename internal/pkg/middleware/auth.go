package middleware

import (
	"context"
	"github.com/gjing1st/hertz-admin/internal/apiserver/rbac"
	"github.com/gjing1st/hertz-admin/internal/apiserver/store"
	"strings"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/gjing1st/hertz-admin/internal/apiserver/model/dict"
	"github.com/gjing1st/hertz-admin/internal/apiserver/model/response"
	"github.com/gjing1st/hertz-admin/internal/apiserver/service"
	"github.com/gjing1st/hertz-admin/pkg/errcode"
	"github.com/gjing1st/hertz-admin/pkg/utils"
)

const (
	headerAuthorization = "Authorization"
	authPre             = "Bearer "
)

func LoginRequired() app.HandlerFunc {
	return loginRequired(func(id uint, token string) (rbac.Actor, error) {
		return rbac.Session(store.DB, id, token)
	})
}
func loginRequired(resolve func(uint, string) (rbac.Actor, error)) app.HandlerFunc {
	return func(c context.Context, ctx *app.RequestContext) {
		tokenStr, ok := strings.CutPrefix(string(ctx.GetHeader(headerAuthorization)), authPre)
		if !ok || tokenStr == "" {
			ctx.Abort()
			response.Failed(ctx, errcode.NoToken)
			return
		}
		var tokenService service.TokenService
		userInfo, err := tokenService.GetInfo(tokenStr)
		if err != nil || userInfo.Id == 0 {
			ctx.Abort()
			response.Failed(ctx, errcode.TokenExpired)
			return
		}
		actor, err := resolve(userInfo.Id, tokenStr)
		if err != nil {
			ctx.Abort()
			response.Failed(ctx, err)
			return
		}
		ctx.Set("actor", actor)
		ctx.Set("userId", actor.ID)
		ctx.Set("username", actor.Name)
		ctx.Set("roleId", actor.Role.ID)
		ctx.Set("sessionToken", tokenStr)
		ctx.Next(c)
	}
}

func AdminRequired() app.HandlerFunc      { return requireRole(false) }
func SuperAdminRequired() app.HandlerFunc { return requireRole(true) }

func requireRole(superOnly bool) app.HandlerFunc {
	return func(c context.Context, ctx *app.RequestContext) {
		role, _ := ctx.Get("roleId")
		id := utils.Int(role)
		if id != dict.RoleIdSuperAdmin && (superOnly || id != dict.RoleIdAdmin) {
			ctx.Abort()
			response.Failed(ctx, errcode.HaUserForbidden)
			return
		}
		ctx.Next(c)
	}
}

func Permission(key string) app.HandlerFunc {
	return func(c context.Context, ctx *app.RequestContext) {
		value, _ := ctx.Get("actor")
		actor, ok := value.(rbac.Actor)
		if !ok || !actor.Allows(key) {
			ctx.Abort()
			response.Failed(ctx, errcode.HaUserForbidden)
			return
		}
		ctx.Next(c)
	}
}
