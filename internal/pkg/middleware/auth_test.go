package middleware

import (
	"encoding/json"
	"github.com/gjing1st/hertz-admin/internal/apiserver/rbac"
	"testing"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/gjing1st/hertz-admin/internal/apiserver/model/entity"
	"github.com/gjing1st/hertz-admin/internal/apiserver/service"
)

func TestRoles(t *testing.T) {
	for _, tc := range []struct {
		role         int
		admin, super bool
	}{{0, false, false}, {1, true, true}, {2, true, false}, {3, false, false}} {
		for _, gate := range []struct {
			fn    app.HandlerFunc
			allow bool
		}{{AdminRequired(), tc.admin}, {SuperAdminRequired(), tc.super}} {
			c := app.NewContext(0)
			if tc.role != 0 {
				c.Set("roleId", tc.role)
			}
			gate.fn(t.Context(), c)
			if c.IsAborted() == gate.allow || !gate.allow && (c.Response.StatusCode() != 403 || !json.Valid(c.Response.Body())) {
				t.Errorf("role %d: %s", tc.role, c.Response.Body())
			}
		}
	}
}

func TestLoginRequired(t *testing.T) {
	s := service.TokenService{}
	token, err := s.GenerateToken(&entity.UserTokenInfo{Id: 5, Name: "sample", RoleId: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer s.RemoveToken(token)
	for _, header := range []string{"", "Bearer ", "Bearer invalid", "Invalid" + token, "Bearer " + token} {
		c := app.NewContext(0)
		c.Request.Header.Set("Authorization", header)
		loginRequired(func(id uint, _ string) (rbac.Actor, error) { return rbac.Actor{ID: id}, nil })(t.Context(), c)
		if header == "Bearer "+token {
			if id, _ := c.Get("userId"); c.IsAborted() || id != uint(5) {
				t.Fatal(id)
			}
		} else if !c.IsAborted() || c.Response.StatusCode() != 401 || !json.Valid(c.Response.Body()) {
			t.Fatal(c.Response.StatusCode())
		}
	}
}
