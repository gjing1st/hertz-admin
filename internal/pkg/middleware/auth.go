package middleware

import (
	"context"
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
		ctx.Set("userId", userInfo.Id)
		ctx.Set("username", userInfo.Name)
		ctx.Set("roleId", userInfo.RoleId)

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
