package service

import (
	"strconv"

	"github.com/gjing1st/hertz-admin/internal/apiserver/model/entity"
	"github.com/gjing1st/hertz-admin/pkg/errcode"
	"github.com/gjing1st/hertz-admin/pkg/utils/rand"
)

type TokenService struct {
}

const tokenPrefix = "admin:"

func (td TokenService) GenerateToken(u *entity.UserTokenInfo) (token string, errCode error) {
	uuid := rand.GoogleUUID32()
	token = "L_admin_" + strconv.Itoa(int(u.Id)) + "_" + uuid

	hKey := tokenPrefix + token
	errCode = gCache.RemoveSet(hKey, *u)

	return
}

func (td TokenService) GetInfo(token string) (u entity.UserTokenInfo, errCode error) {
	hKey := tokenPrefix + token
	v, err := gCache.Get(hKey)
	if err != nil {
		return u, err
	}
	info, ok := v.(entity.UserTokenInfo)
	if !ok || info.Id == 0 {
		return u, errcode.TokenExpired
	}
	return info, nil
}

func (td TokenService) RemoveToken(token string) bool {
	hKey := tokenPrefix + token
	return gCache.Remove(hKey)
}
