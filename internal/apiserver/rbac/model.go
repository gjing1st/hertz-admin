package rbac

import (
	"slices"
	"strings"

	"github.com/gjing1st/hertz-admin/internal/apiserver/model/dict"
	"github.com/gjing1st/hertz-admin/internal/apiserver/model/entity"
	"github.com/gjing1st/hertz-admin/pkg/errcode"
	"gorm.io/gorm"
)

const (
	SystemRead = "system:read"
	UserRead   = "user:read"
	UserCreate = "user:create"
	UserUpdate = "user:update"
	UserDelete = "user:delete"
	UserReset  = "user:reset"
	RoleRead   = "role:read"
	RoleWrite  = "role:write"
	MenuRead   = "menu:read"
	MenuWrite  = "menu:write"
)

// Only the super administrator can change the authorization policy.
var assignable = []string{SystemRead, UserRead, UserCreate, UserUpdate, UserDelete, UserReset, RoleRead, MenuRead}

func Permissions() []string { return append(slices.Clone(assignable), RoleWrite, MenuWrite) }

type Role struct {
	ID          int      `json:"id" gorm:"primaryKey"`
	Name        string   `json:"name" gorm:"size:64;uniqueIndex;not null"`
	Status      int      `json:"status"`
	Permissions []string `json:"permissions" gorm:"serializer:json;type:text"`
}

func (Role) TableName() string { return "ha_roles" }

type Menu struct {
	ID         int     `json:"id" gorm:"primaryKey"`
	ParentID   int     `json:"parent_id" gorm:"index"`
	Name       string  `json:"name" gorm:"size:64"`
	Path       string  `json:"path" gorm:"size:255"`
	Permission string  `json:"permission" gorm:"size:64"`
	Sort       int     `json:"sort"`
	Status     int     `json:"status"`
	Children   []*Menu `json:"children,omitempty" swaggerignore:"true" gorm:"-"`
}

func (Menu) TableName() string { return "ha_menus" }

type Actor struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
	Role Role   `json:"role"`
}

func (a Actor) Allows(key string) bool {
	if a.ID == 0 || a.Role.Status != dict.StatusEnable {
		return false
	}
	if key == "" {
		return true
	}
	if a.Role.ID == dict.RoleIdSuperAdmin {
		return slices.Contains(Permissions(), key)
	}
	return slices.Contains(assignable, key) && slices.Contains(a.Role.Permissions, key)
}

// Session reloads the persisted token, account and grants on every protected request.
func Session(db *gorm.DB, id uint, token string) (Actor, error) {
	var a Actor
	var u entity.User
	if token == "" || id == 0 {
		return a, errcode.TokenExpired
	}
	err := db.Select("id", "name", "role_id", "status", "token").First(&u, id).Error
	if err == gorm.ErrRecordNotFound {
		return a, errcode.TokenExpired
	}
	if err != nil {
		return a, errcode.DBFindErr
	}
	if u.Token != token || u.Status != dict.StatusEnable {
		return a, errcode.TokenExpired
	}
	a.ID = u.ID
	a.Name = u.Name
	a.Role, err = ActiveRole(db, u.RoleId)
	return a, err
}

func ActiveRole(db *gorm.DB, id int) (Role, error) {
	if id == 0 {
		return Role{Name: "普通用户", Status: 1, Permissions: []string{}}, nil
	}
	var role Role
	err := db.First(&role, id).Error
	if err == gorm.ErrRecordNotFound || err == nil && role.Status != dict.StatusEnable {
		return Role{}, errcode.HaUserForbidden
	}
	if err != nil {
		return Role{}, errcode.DBFindErr
	}
	return role, nil
}

func validText(s string, max int) bool { return strings.TrimSpace(s) != "" && len([]rune(s)) <= max }
func validStatus(s int) bool           { return s == 1 || s == 2 }
