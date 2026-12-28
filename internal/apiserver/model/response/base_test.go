package response

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/gjing1st/hertz-admin/pkg/errcode"
)

func TestFailed(t *testing.T) {
	for _, tc := range []struct {
		err    error
		code   errcode.Err
		status int
	}{
		{fmt.Errorf("internal detail: %w", errcode.DBFindErr), errcode.DBFindErr, 500},
		{fmt.Errorf("internal detail"), errcode.ErrCode, 500},
		{errcode.HaSysParamErr, errcode.HaSysParamErr, 400},
		{errcode.TokenExpired, errcode.TokenExpired, 401},
		{errcode.HaUserForbidden, errcode.HaUserForbidden, 403},
	} {
		c := app.NewContext(0)
		Failed(c, tc.err)
		var body struct {
			Code errcode.Err
			Msg  string
			Data any
		}
		if err := json.Unmarshal(c.Response.Body(), &body); err != nil || body.Code != tc.code || body.Msg != tc.code.Error() || body.Data != nil || c.Response.StatusCode() != tc.status {
			t.Fatalf("%s: %v", c.Response.Body(), err)
		}
	}
}
