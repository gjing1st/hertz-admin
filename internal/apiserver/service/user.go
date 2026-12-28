package service

import (
	"errors"
	"hash/crc32"
	"strings"
	"sync"

	"github.com/gjing1st/hertz-admin/internal/apiserver/model/entity"
	"github.com/gjing1st/hertz-admin/internal/apiserver/model/request"
	"github.com/gjing1st/hertz-admin/internal/apiserver/model/response"
	"github.com/gjing1st/hertz-admin/internal/apiserver/rbac"
	"github.com/gjing1st/hertz-admin/internal/apiserver/store"
	"github.com/gjing1st/hertz-admin/internal/apiserver/store/database"
	"github.com/gjing1st/hertz-admin/pkg/errcode"
	"github.com/gjing1st/hertz-admin/pkg/utils/gm"
)

type UserService struct {
}

var userDB = database.UserDB{}

func (us *UserService) CreateUser(req *request.UserCreate) (errCode error) {
	_, err := userDB.GetByNameLoginType(req.Name, req.LoginType)
	if err == nil {
		return errcode.UserNameExist
	}
	if !errors.Is(err, errcode.UserNotFound) {
		return err
	}
	var data entity.User
	data.Name = req.Name

	data.Password = gm.EncryptPasswd(data.Name, req.Pin)
	data.LoginType = req.LoginType
	data.RoleId = req.RoleId
	_, errCode = userDB.Create(nil, &data)
	return
}

func (us *UserService) Login(req *request.UserLogin) (res response.UserLogin, err error) {
	if strings.TrimSpace(req.Phone) == "" || req.Password == "" {
		return res, errcode.HaSysParamErr
	}
	// Serialize session replacement for the same phone in this process.
	lock := &loginLocks[crc32.ChecksumIEEE([]byte(req.Phone))%64]
	lock.Lock()
	defer lock.Unlock()
	user, err := userDB.GetByPhone(req.Phone)
	if err != nil {
		return res, err
	}
	if !gm.CheckPasswd(user.Name, req.Password, user.Password) {
		return res, errcode.PasswordErr
	}
	if user.Status != 1 {
		return res, errcode.HaUserForbidden
	}
	if _, err = rbac.ActiveRole(store.DB, user.RoleId); err != nil {
		return res, err
	}
	tokens := TokenService{}
	info := entity.UserTokenInfo{Id: user.ID, Name: user.Name, RoleId: user.RoleId, LoginType: user.LoginType}
	token, err := tokens.GenerateToken(&info)
	if err != nil {
		return res, err
	}
	if err = userDB.UpdateToken(user.ID, token, user.Password, user.Phone); err != nil {
		tokens.RemoveToken(token)
		return res, err
	}
	if user.Token != "" {
		tokens.RemoveToken(user.Token)
	}
	user.Token = token
	res.User = user
	return res, nil
}

var loginLocks [64]sync.Mutex

func (us *UserService) List(req *request.UserList) (list interface{}, total int64, err error) {
	list, total, err = userDB.List(req)
	return
}

func (us *UserService) InfoByName(name string) (list interface{}, total int64, err error) {
	user, err := userDB.GetByName(name)
	if err != nil {
		return nil, 0, err
	}
	return []*entity.User{user}, 1, nil
}

func (us *UserService) DeleteUser(req *request.UserDelete) (err error) {
	err = userDB.DeleteById(nil, req.ID)
	return
}

func (us *UserService) ChangePasswd(req *request.ChangePasswd, username string, loginType int) error {
	user, err := userDB.GetByNameLoginType(username, loginType)
	if err != nil {
		return err
	}

	ok := gm.CheckPasswd(username, req.OldPassword, user.Password)
	if !ok {
		err = errcode.PasswordErr
		return err
	}
	user.Password = gm.EncryptPasswd(username, req.NewPassword)
	return userDB.UpdatePwd(user)
}

func (us *UserService) Register(req *request.UserRegister) (err error) {
	if strings.TrimSpace(req.Username) == "" || strings.TrimSpace(req.Phone) == "" || req.Password == "" {
		return errcode.HaSysParamErr
	}
	_, err = userDB.GetByPhone(req.Phone)
	if err == nil {
		return errcode.UserNameExist
	}
	if !errors.Is(err, errcode.UserNotFound) {
		return err
	}
	_, err = userDB.Create(nil, &entity.User{Name: req.Username, Phone: req.Phone, NickName: req.Username, Password: gm.EncryptPasswd(req.Username, req.Password)})
	return err
}
