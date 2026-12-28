package controller

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/gjing1st/hertz-admin/internal/apiserver/model/entity"
	"github.com/gjing1st/hertz-admin/internal/apiserver/model/request"
	"github.com/gjing1st/hertz-admin/internal/apiserver/model/response"
	"github.com/gjing1st/hertz-admin/internal/apiserver/service"
	"github.com/gjing1st/hertz-admin/internal/apiserver/store"
	"github.com/gjing1st/hertz-admin/pkg/errcode"
)

type UserController struct {
	BaseController
	login    func(*request.UserLogin) (response.UserLogin, error)
	register func(*request.UserRegister) error
}

func NewUserController() *UserController {
	users := &service.UserService{}
	return &UserController{BaseController: BaseController{record: recordAsync}, login: users.Login, register: users.Register}
}

// Login godoc
// @Summary 用户登录
// @Description 用户登录
// @Param data body request.UserLogin true "手机号和密码"
// @contact.name GJing
// @contact.email gjing1st@gmail.com
// @Accept application/json
// @Success 200 {object} response.UserLogin "操作成功"
// @Failure 500 {object} string
// @Router /user/login [post]
func (uc *UserController) Login(ctx context.Context, c *app.RequestContext) {
	var req request.UserLogin
	if err := c.BindJSON(&req); err != nil {
		response.ParamErr(c)
		return
	}
	res, err := uc.login(&req)
	uc.respond(c, "登录", res, err)
}

// Logout godoc
// @Summary 登出
// @Security BearerAuth
// @Description
// @contact.name GJing
// @contact.email gjing1st@gmail.com
// @Accept application/json
// @Success 200 {object} string "操作成功"
// @Failure 500 {object} string
// @Router /logout [post]
func (uc *UserController) Logout(ctx context.Context, c *app.RequestContext) {
	token := c.GetString("sessionToken")
	if err := store.DB.Model(&entity.User{}).Where("id = ? AND token = ?", c.GetUint("userId"), token).Update("token", "").Error; err != nil {
		uc.respond(c, "登出", nil, errcode.DBUpdateErr)
		return
	}
	service.TokenService{}.RemoveToken(token)
	uc.respond(c, "登出", nil, nil)
}

// @Summary 手机号注册普通用户
// @Param data body request.UserRegister true "注册信息"
// @Success 200 {object} response.Response
// @Router /user/register [post]
func (uc *UserController) Register(ctx context.Context, c *app.RequestContext) {
	var req request.UserRegister
	if err := c.BindJSON(&req); err != nil {
		response.ParamErr(c)
		return
	}

	uc.respond(c, "用户注册", nil, uc.register(&req))
}
