package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strconv"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/gjing1st/hertz-admin/internal/apiserver/model/response"
	"github.com/gjing1st/hertz-admin/internal/apiserver/rbac"
	"github.com/gjing1st/hertz-admin/internal/apiserver/store"
	"github.com/gjing1st/hertz-admin/pkg/errcode"
)

type Read func(rbac.Access, *app.RequestContext) (any, error)
type Write func(rbac.Access, int, *app.RequestContext) (any, error)

func Query(fn Read) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		actor := c.MustGet("actor").(rbac.Actor)
		data, err := fn(rbac.Access{DB: store.DB.WithContext(ctx), Actor: actor}, c)
		if err != nil {
			response.Failed(c, err)
			return
		}
		response.OkWithData(c, data)
	}
}

func Mutation(permission string, fn Write) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		id, ok := pathID(c)
		if !ok {
			response.ParamErr(c)
			return
		}
		var data any
		err := rbac.Mutate(store.DB.WithContext(ctx), c.GetUint("userId"), c.GetString("sessionToken"), permission, func(a rbac.Access) error {
			var e error
			data, e = fn(a, id, c)
			return e
		})
		(BaseController{record: recordAsync}).respond(c, string(c.Method())+" "+string(c.Path()), data, err)
	}
}

func pathID(c *app.RequestContext) (int, bool) {
	raw := c.Param("id")
	if raw == "" {
		return 0, true
	}
	id, err := strconv.Atoi(raw)
	return id, err == nil && id > 0
}

func decode(c *app.RequestContext, out any, required ...string) error {
	body := bytes.TrimSpace(c.Request.Body())
	if len(body) == 0 || body[0] != '{' || len(body) > 65536 {
		return errcode.HaSysParamErr
	}
	// On replacement, omitted fields must not silently revoke grants or make menus public.
	if len(required) > 0 {
		var fields map[string]json.RawMessage
		if json.Unmarshal(body, &fields) != nil {
			return errcode.HaSysParamErr
		}
		for _, key := range required {
			if raw := fields[key]; len(raw) == 0 || string(raw) == "null" {
				return errcode.HaSysParamErr
			}
		}
	}
	d := json.NewDecoder(bytes.NewReader(body))
	d.DisallowUnknownFields()
	if d.Decode(out) != nil || d.Decode(new(any)) != io.EOF {
		return errcode.HaSysParamErr
	}
	return nil
}

// @Summary 当前用户
// @Tags me
// @Security BearerAuth
// @Success 200 {object} response.Response
// @Failure 401,403 {object} response.Response
// @Router /me [get]
func Current(a rbac.Access, _ *app.RequestContext) (any, error) { return a.Actor, nil }

// @Summary 可见菜单树
// @Tags me
// @Security BearerAuth
// @Success 200 {object} response.Response
// @Failure 401,403 {object} response.Response
// @Router /me/menus [get]
func Navigation(a rbac.Access, _ *app.RequestContext) (any, error) { return a.Menus(false) }

// @Summary 完整菜单树
// @Tags menus
// @Security BearerAuth
// @Description menu:read
// @Success 200 {object} response.Response
// @Failure 401,403 {object} response.Response
// @Router /menus [get]
func Menus(a rbac.Access, _ *app.RequestContext) (any, error) { return a.Menus(true) }

// @Summary 角色及授权列表
// @Tags roles
// @Security BearerAuth
// @Description role:read
// @Success 200 {object} response.Response
// @Failure 401,403 {object} response.Response
// @Router /roles [get]
func Roles(a rbac.Access, _ *app.RequestContext) (any, error) { return a.Roles() }

// @Summary 权限目录
// @Tags permissions
// @Security BearerAuth
// @Description role:read
// @Success 200 {object} response.Response
// @Failure 401,403 {object} response.Response
// @Router /permissions [get]
func Permissions(_ rbac.Access, _ *app.RequestContext) (any, error) { return rbac.Permissions(), nil }

// @Summary 用户分页查询
// @Tags users
// @Security BearerAuth
// @Description user:read
// @Param page query int false "page"
// @Param page_size query int false "page_size"
// @Param keyword query string false "keyword"
// @Param role_id query int false "role_id"
// @Param status query int false "status"
// @Success 200 {object} response.Response
// @Failure 401,403 {object} response.Response
// @Router /users [get]
func Users(a rbac.Access, c *app.RequestContext) (any, error) {
	page, e1 := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, e2 := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	role, e3 := strconv.Atoi(c.DefaultQuery("role_id", "-1"))
	status, e4 := strconv.Atoi(c.DefaultQuery("status", "0"))
	if e1 != nil || e2 != nil || e3 != nil || e4 != nil || page < 1 || page > 1000000 || size < 1 || size > 100 || role < -1 || status < 0 || status > 2 {
		return nil, errcode.HaSysParamErr
	}
	rows, total, err := a.Users(page, size, c.Query("keyword"), role, status)
	return response.PageResult{List: rows, Total: total, Page: page, PageSize: size}, err
}

// @Summary 用户详情
// @Tags users
// @Security BearerAuth
// @Description user:read
// @Param id path int true "ID"
// @Success 200 {object} response.Response
// @Failure 401,403 {object} response.Response
// @Router /users/{id} [get]
func UserDetail(a rbac.Access, c *app.RequestContext) (any, error) {
	id, ok := pathID(c)
	if !ok || id == 0 {
		return nil, errcode.HaSysParamErr
	}
	return a.User(id)
}

// @Summary 创建用户
// @Tags users
// @Security BearerAuth
// @Description user:create
// @Param data body rbac.UserInput true "请求参数"
// @Success 200 {object} response.Response
// @Failure 401,403 {object} response.Response
// @Router /users [post]
func CreateUser(a rbac.Access, _ int, c *app.RequestContext) (any, error) { return UpdateUser(a, 0, c) }

// @Summary 修改用户
// @Tags users
// @Security BearerAuth
// @Description user:update
// @Param id path int true "ID"
// @Param data body rbac.UserInput true "请求参数"
// @Success 200 {object} response.Response
// @Failure 401,403 {object} response.Response
// @Router /users/{id} [put]
func UpdateUser(a rbac.Access, id int, c *app.RequestContext) (any, error) {
	var in rbac.UserInput
	var required []string
	if id != 0 {
		required = []string{"role_id"}
	}
	if err := decode(c, &in, required...); err != nil {
		return nil, err
	}
	if in.ID != 0 && in.ID != uint(id) {
		return nil, errcode.HaSysParamErr
	}
	err := a.SaveUser(id, &in)
	return in.User, err
}

// @Summary 创建角色
// @Tags roles
// @Security BearerAuth
// @Description role:write
// @Param data body rbac.Role true "请求参数"
// @Success 200 {object} response.Response
// @Failure 401,403 {object} response.Response
// @Router /roles [post]
func CreateRole(a rbac.Access, _ int, c *app.RequestContext) (any, error) { return UpdateRole(a, 0, c) }

// @Summary 修改角色
// @Tags roles
// @Security BearerAuth
// @Description role:write
// @Param id path int true "ID"
// @Param data body rbac.Role true "请求参数"
// @Success 200 {object} response.Response
// @Failure 401,403 {object} response.Response
// @Router /roles/{id} [put]
func UpdateRole(a rbac.Access, id int, c *app.RequestContext) (any, error) {
	var in rbac.Role
	var required []string
	if id != 0 {
		required = []string{"permissions"}
	}
	if err := decode(c, &in, required...); err != nil {
		return nil, err
	}
	if in.ID != 0 && in.ID != id {
		return nil, errcode.HaSysParamErr
	}
	err := a.SaveRole(id, &in)
	return in, err
}

// @Summary 创建菜单
// @Tags menus
// @Security BearerAuth
// @Description menu:write
// @Param data body rbac.Menu true "请求参数"
// @Success 200 {object} response.Response
// @Failure 401,403 {object} response.Response
// @Router /menus [post]
func CreateMenu(a rbac.Access, _ int, c *app.RequestContext) (any, error) { return UpdateMenu(a, 0, c) }

// @Summary 修改菜单
// @Tags menus
// @Security BearerAuth
// @Description menu:write
// @Param id path int true "ID"
// @Param data body rbac.Menu true "请求参数"
// @Success 200 {object} response.Response
// @Failure 401,403 {object} response.Response
// @Router /menus/{id} [put]
func UpdateMenu(a rbac.Access, id int, c *app.RequestContext) (any, error) {
	var in rbac.Menu
	var required []string
	if id != 0 {
		required = []string{"permission"}
	}
	if err := decode(c, &in, required...); err != nil {
		return nil, err
	}
	if in.Children != nil || (in.ID != 0 && in.ID != id) {
		return nil, errcode.HaSysParamErr
	}
	err := a.SaveMenu(id, &in)
	return in, err
}

// @Summary 修改本人密码
// @Tags me
// @Security BearerAuth
// @Param data body rbac.Password true "请求参数"
// @Success 200 {object} response.Response
// @Failure 401,403 {object} response.Response
// @Router /me/password [put]
func ChangePassword(a rbac.Access, _ int, c *app.RequestContext) (any, error) {
	return ResetPassword(a, 0, c)
}

// @Summary 重置用户密码
// @Tags users
// @Security BearerAuth
// @Description user:reset
// @Param id path int true "ID"
// @Param data body rbac.Password true "请求参数"
// @Success 200 {object} response.Response
// @Failure 401,403 {object} response.Response
// @Router /users/{id}/password [put]
func ResetPassword(a rbac.Access, id int, c *app.RequestContext) (any, error) {
	var p rbac.Password
	if err := decode(c, &p); err != nil {
		return nil, err
	}
	return nil, a.SetPassword(id, p)
}

// @Summary 删除用户
// @Tags users
// @Security BearerAuth
// @Description user:delete
// @Param id path int true "ID"
// @Success 200 {object} response.Response
// @Failure 401,403 {object} response.Response
// @Router /users/{id} [delete]
func DeleteUser(a rbac.Access, id int, _ *app.RequestContext) (any, error) {
	return nil, a.DeleteUser(id)
}

// @Summary 删除角色
// @Tags roles
// @Security BearerAuth
// @Description role:write
// @Param id path int true "ID"
// @Success 200 {object} response.Response
// @Failure 401,403 {object} response.Response
// @Router /roles/{id} [delete]
func DeleteRole(a rbac.Access, id int, _ *app.RequestContext) (any, error) {
	return nil, a.DeleteRole(id)
}

// @Summary 删除菜单
// @Tags menus
// @Security BearerAuth
// @Description menu:write
// @Param id path int true "ID"
// @Success 200 {object} response.Response
// @Failure 401,403 {object} response.Response
// @Router /menus/{id} [delete]
func DeleteMenu(a rbac.Access, id int, _ *app.RequestContext) (any, error) {
	return nil, a.DeleteMenu(id)
}
