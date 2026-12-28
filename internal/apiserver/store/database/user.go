package database

import (
	"errors"
	"time"

	"github.com/gjing1st/hertz-admin/internal/apiserver/model/entity"
	"github.com/gjing1st/hertz-admin/internal/apiserver/model/request"
	"github.com/gjing1st/hertz-admin/internal/apiserver/rbac"
	"github.com/gjing1st/hertz-admin/internal/apiserver/store"
	"github.com/gjing1st/hertz-admin/internal/pkg/functions"
	errcode "github.com/gjing1st/hertz-admin/pkg/errcode"
	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserDB struct {
}

func (um UserDB) Create(tx *gorm.DB, user *entity.User) (id uint, errCode error) {
	if tx == nil {
		tx = store.DB
	}
	if user.PwdUpdatedAt.IsZero() {
		user.PwdUpdatedAt = time.Now()
	}

	err := tx.Create(user).Error
	if err != nil {
		if errcode.IsDuplicateKeyError(err) {
			return 0, errcode.UserNameExist
		}
		functions.AddErrLog(log.Fields{"err": err, "msg": "创建用户失败"})
		return id, errcode.DBCreateErr
	}
	return user.ID, nil
}

func findUser(query string, args ...any) (*entity.User, error) {
	var user entity.User
	err := store.DB.Where(query, args...).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errcode.UserNotFound
	}
	if err != nil {
		functions.AddErrLog(log.Fields{"err": err, "msg": "查询用户失败"})
		return nil, errcode.DBFindErr
	}
	return &user, nil
}

func (UserDB) GetByName(name string) (*entity.User, error) { return findUser("name = ?", name) }
func (UserDB) GetByNameLoginType(name string, loginType int) (*entity.User, error) {
	return findUser("name = ? AND login_type = ?", name, loginType)
}

func (UserDB) GetByPhone(phone string) (*entity.User, error) { return findUser("phone = ?", phone) }

// UpdateToken locks the role before the user, matching the order used for
// disabling a role. Recheck the account snapshot before issuing the session.
func (UserDB) UpdateToken(user *entity.User, token string) error {
	err := store.DB.Transaction(func(tx *gorm.DB) error {
		if user.RoleId != 0 {
			if _, err := rbac.ActiveRole(tx.Clauses(clause.Locking{Strength: "SHARE"}), user.RoleId); err != nil {
				return err
			}
		}
		var current entity.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&current, user.ID).Error; err != nil {
			return err
		}
		if current.Status != 1 || current.RoleId != user.RoleId || current.Password != user.Password || current.Phone != user.Phone {
			return errcode.HaUserForbidden
		}
		return tx.Model(&current).Updates(map[string]any{"token": token, "err_num": 0}).Error
	})
	if err == nil {
		return nil
	}
	if code, ok := errors.AsType[errcode.Err](err); ok {
		return code
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errcode.UserNotFound
	}
	return errcode.DBUpdateErr
}

func (um UserDB) List(req *request.UserList) (users []entity.User, total int64, errCode error) {
	db := store.DB.Model(&entity.User{})
	if req.Keyword != "" {
		db = db.Where("name like ?", "%"+req.Keyword+"%")
	}
	if len(req.RoleId) > 0 {
		db = db.Where("role_id in ?", req.RoleId)
	}
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, errcode.DBFindErr
	}
	limit := req.PageSize
	offset := req.PageSize * (req.Page - 1)
	err := db.Limit(limit).Offset(offset).Order("id desc").Find(&users).Error
	if err != nil {
		functions.AddErrLog(log.Fields{"err": err, "msg": "查询用户列表失败"})
		errCode = errcode.DBFindErr
	}

	return
}

func (um UserDB) DeleteById(tx *gorm.DB, userid int) (errCode error) {
	if tx == nil {
		tx = store.DB
	}
	err := tx.Where("id = ?", userid).Delete(&entity.User{}).Error
	if err != nil {
		functions.AddErrLog(log.Fields{"err": err, "msg": "删除用户失败"})
		return errcode.DBDeleteErr
	}
	return
}

func (um UserDB) Count() (total int64, err error) {
	err = store.DB.Model(&entity.User{}).Count(&total).Error
	if err != nil {
		functions.AddErrLog(log.Fields{"err": err, "msg": "统计用户失败"})
		err = errcode.DBFindErr
		return
	}
	return
}

func (UserDB) UpdatePwd(user *entity.User) error {
	result := store.DB.Model(user).Updates(map[string]any{"password": user.Password, "pwd_updated_at": time.Now(), "err_num": 0})
	if result.Error != nil {
		return errcode.DBUpdateErr
	}
	if result.RowsAffected == 0 {
		return errcode.UserNotFound
	}
	return nil
}
