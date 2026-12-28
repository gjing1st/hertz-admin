package service

import (
	"errors"
	"testing"

	"github.com/gjing1st/hertz-admin/internal/apiserver/model/entity"
	"github.com/gjing1st/hertz-admin/internal/apiserver/model/request"
	"github.com/gjing1st/hertz-admin/pkg/errcode"
)

func TestRequiredFields(t *testing.T) {
	var s UserService
	if err := s.Register(&request.UserRegister{}); !errors.Is(err, errcode.HaSysParamErr) {
		t.Fatal(err)
	}
	if _, err := s.Login(&request.UserLogin{}); !errors.Is(err, errcode.HaSysParamErr) {
		t.Fatal(err)
	}
}

func TestTokenLifecycle(t *testing.T) {
	s := TokenService{}
	info := entity.UserTokenInfo{Id: 42, RoleId: 2, Name: "tester", LoginType: 1}
	token, err := s.GenerateToken(&info)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := s.GetInfo(token); err != nil || got != info {
		t.Fatalf("%+v %v", got, err)
	}
	if !s.RemoveToken(token) {
		t.Fatal("logout failed")
	}
	if _, err = s.GetInfo(token); !errors.Is(err, errcode.TokenExpired) {
		t.Fatal(err)
	}
	if err = gCache.RemoveSet(tokenPrefix+token, "invalid"); err != nil {
		t.Fatal(err)
	}
	defer s.RemoveToken(token)
	if _, err = s.GetInfo(token); !errors.Is(err, errcode.TokenExpired) {
		t.Fatal(err)
	}
}
