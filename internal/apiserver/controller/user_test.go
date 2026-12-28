package controller

import (
	"encoding/json"
	"testing"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/gjing1st/hertz-admin/internal/apiserver/model/dict"
	"github.com/gjing1st/hertz-admin/internal/apiserver/model/entity"
	"github.com/gjing1st/hertz-admin/internal/apiserver/model/request"
	"github.com/gjing1st/hertz-admin/internal/apiserver/model/response"
	"github.com/gjing1st/hertz-admin/pkg/errcode"
)

func TestUnknownUserWritesOneResponse(t *testing.T) {
	var logs []entity.SysLog
	var uc UserController
	uc.record = func(entry entity.SysLog) { logs = append(logs, entry) }
	uc.login = func(*request.UserLogin) (response.UserLogin, error) {
		return response.UserLogin{}, errcode.UserNotFound
	}
	c := app.NewContext(0)
	c.SetClientIPFunc(func(*app.RequestContext) string { return "127.0.0.1" })
	c.Request.SetBodyString(`{"phone":"123","password":"sample"}`)
	uc.Login(t.Context(), c)
	var body struct{ Code errcode.Err }
	if err := json.Unmarshal(c.Response.Body(), &body); err != nil || body.Code != errcode.UserNotFound {
		t.Fatalf("%s: %v", c.Response.Body(), err)
	}
	if len(logs) != 1 || logs[0].Result != dict.AdminLogResultFail || logs[0].RequestData != "" {
		t.Fatalf("%+v", logs)
	}
}
