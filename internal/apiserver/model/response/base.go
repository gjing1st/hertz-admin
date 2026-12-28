package response

import (
	"errors"
	"net/http"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/gjing1st/hertz-admin/pkg/errcode"
)

type Response struct {
	Code error       `json:"code" swaggertype:"integer"`
	Data interface{} `json:"data"`
	Msg  string      `json:"msg"`
}

// PageResult 分页格式
type PageResult struct {
	List     interface{} `json:"list"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

func send(c *app.RequestContext, status int, err error, data any) {
	code, ok := errors.AsType[errcode.Err](err)
	if !ok {
		code = errcode.ErrCode
	}
	c.JSON(status, Response{Code: code, Data: data, Msg: code.Error()})
}

func OkWithData(c *app.RequestContext, data any) { send(c, http.StatusOK, errcode.SuccessCode, data) }
func Failed(c *app.RequestContext, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, errcode.ResourceMissing):
		status = http.StatusNotFound
	case errors.Is(err, errcode.ResourceConflict):
		status = http.StatusConflict
	case errors.Is(err, errcode.HaSysParamErr):
		status = http.StatusBadRequest
	case errors.Is(err, errcode.NoToken), errors.Is(err, errcode.TokenExpired):
		status = http.StatusUnauthorized
	case errors.Is(err, errcode.HaUserForbidden):
		status = http.StatusForbidden
	}
	send(c, status, err, nil)
}

func ParamErr(c *app.RequestContext) { Failed(c, errcode.HaSysParamErr) }
