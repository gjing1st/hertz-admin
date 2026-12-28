package rbac

import (
	"strings"
	"time"

	"github.com/gjing1st/hertz-admin/internal/apiserver/model/entity"
	"github.com/gjing1st/hertz-admin/pkg/errcode"
	"github.com/gjing1st/hertz-admin/pkg/utils/gm"
	"gorm.io/gorm/clause"
)

type User struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	Phone    string `json:"phone"`
	NickName string `json:"nick_name"`
	RoleID   int    `json:"role_id"`
	Status   int    `json:"status"`
}
type UserInput struct {
	User
	Password string `json:"password"`
}
type Password struct {
	Old string `json:"old_password"`
	New string `json:"password"`
}

func (a Access) Users(page, size int, keyword string, role, status int) ([]User, int64, error) {
	db := a.DB.Model(&entity.User{})
	if keyword != "" {
		q := "%" + keyword + "%"
		db = db.Where("(name LIKE ? OR phone LIKE ? OR nick_name LIKE ?)", q, q, q)
	}
	if role >= 0 {
		db = db.Where("role_id = ?", role)
	}
	if status != 0 {
		db = db.Where("status = ?", status)
	}
	var n int64
	if err := db.Count(&n).Error; err != nil {
		return nil, 0, errcode.DBFindErr
	}
	var rows []User
	if err := db.Select("id,name,phone,nick_name,role_id,status").Order("id DESC").Limit(size).Offset((page - 1) * size).Find(&rows).Error; err != nil {
		return nil, 0, errcode.DBFindErr
	}
	return rows, n, nil
}

func (a Access) User(id int) (User, error) {
	var row User
	result := a.DB.Model(&entity.User{}).Select("id,name,phone,nick_name,role_id,status").Where("id = ?", id).Scan(&row)
	if result.Error != nil {
		return row, errcode.DBFindErr
	}
	if row.ID == 0 {
		return row, errcode.ResourceMissing
	}
	return row, nil
}

// Delegated administrators may only manage ordinary accounts.
func (a Access) target(id int) (*entity.User, error) {
	var u entity.User
	if err := a.DB.Clauses(clause.Locking{Strength: "UPDATE"}).First(&u, id).Error; err != nil {
		return nil, err
	}
	if u.ID == a.Actor.ID || u.RoleId == 1 || (a.Actor.Role.ID != 1 && u.RoleId != 0) {
		return nil, errcode.HaUserForbidden
	}
	return &u, nil
}

func (a Access) SaveUser(id int, in *UserInput) error {
	in.Phone = strings.TrimSpace(in.Phone)
	in.Name = strings.TrimSpace(in.Name)
	if !validText(in.Phone, 20) || !validText(in.NickName, 255) || !validStatus(in.Status) || in.RoleID < 0 {
		return errcode.HaSysParamErr
	}
	if in.RoleID == 1 || (in.RoleID != 0 && a.Actor.Role.ID != 1) {
		return errcode.HaUserForbidden
	}
	if in.RoleID != 0 {
		if err := a.DB.Where("status = 1").First(&Role{}, in.RoleID).Error; err != nil {
			return err
		}
	}
	if id == 0 {
		if !validText(in.Name, 255) || !validPassword(in.Password) {
			return errcode.HaSysParamErr
		}
		u := entity.User{Name: in.Name, NickName: in.NickName, Phone: in.Phone, RoleId: in.RoleID, Status: in.Status,
			Password: gm.EncryptPasswd(in.Name, in.Password), PwdUpdatedAt: time.Now()}
		if err := a.DB.Create(&u).Error; err != nil {
			return err
		}
		in.ID = u.ID
		return nil
	}
	u, err := a.target(id)
	if err != nil {
		return err
	}
	if in.Password != "" || (in.Name != "" && in.Name != u.Name) {
		return errcode.HaSysParamErr
	}
	in.ID = u.ID
	in.Name = u.Name
	changes := map[string]any{"nick_name": in.NickName, "phone": in.Phone, "role_id": in.RoleID, "status": in.Status}
	if in.RoleID != u.RoleId || in.Status != u.Status || in.Phone != u.Phone {
		changes["token"] = ""
	}
	return a.DB.Model(u).Updates(changes).Error
}

func validPassword(p string) bool { return len(p) >= 12 && len(p) <= 256 && strings.TrimSpace(p) != "" }

func (a Access) SetPassword(id int, p Password) error {
	if !validPassword(p.New) {
		return errcode.HaSysParamErr
	}
	var u *entity.User
	if id == 0 {
		u = &entity.User{}
		if err := a.DB.Clauses(clause.Locking{Strength: "UPDATE"}).First(u, a.Actor.ID).Error; err != nil {
			return err
		}
		if !gm.CheckPasswd(u.Name, p.Old, u.Password) {
			return errcode.HaUserForbidden
		}
	} else {
		var err error
		u, err = a.target(id)
		if err != nil {
			return err
		}
	}
	return a.DB.Model(u).Updates(map[string]any{"password": gm.EncryptPasswd(u.Name, p.New), "pwd_updated_at": time.Now(), "err_num": 0, "token": ""}).Error
}

func (a Access) DeleteUser(id int) error {
	u, err := a.target(id)
	if err != nil {
		return err
	}
	return a.DB.Delete(u).Error
}
