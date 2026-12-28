package initdata

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/gjing1st/hertz-admin/internal/apiserver/model/entity"
	"github.com/gjing1st/hertz-admin/internal/apiserver/rbac"
	"github.com/gjing1st/hertz-admin/pkg/utils/gm"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// SeedAccess also supports the legacy superAdmin12 row with no phone number.
func SeedAccess(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		root := rbac.Role{ID: 1, Name: "超级管理员", Status: 1, Permissions: rbac.Permissions()}
		var n int64
		if err := tx.Model(&rbac.Role{}).Where("id = 1").Count(&n).Error; err != nil {
			return err
		}
		if n == 0 {
			roles := []rbac.Role{root, {ID: 2, Name: "管理员", Status: 1, Permissions: []string{rbac.SystemRead, rbac.UserRead, rbac.UserCreate, rbac.UserUpdate, rbac.UserReset, rbac.UserDelete, rbac.RoleRead, rbac.MenuRead}}}
			// Reserve legacy role IDs so creating a new role never grants access to orphaned accounts.
			var legacy []int
			if err := tx.Model(&entity.User{}).Distinct("role_id").Where("role_id > 2").Pluck("role_id", &legacy).Error; err != nil {
				return err
			}
			for _, id := range legacy {
				roles = append(roles, rbac.Role{ID: id, Name: fmt.Sprintf("旧角色-%d", id), Status: 2})
			}
			if err := tx.Create(&roles).Error; err != nil {
				return err
			}
			menus := []rbac.Menu{
				{ID: 1, Name: "系统管理", Status: 1},
				{ParentID: 1, Name: "用户管理", Path: "/users", Permission: rbac.UserRead, Status: 1, Sort: 1},
				{ParentID: 1, Name: "角色管理", Path: "/roles", Permission: rbac.RoleRead, Status: 1, Sort: 2},
				{ParentID: 1, Name: "菜单管理", Path: "/menus", Permission: rbac.MenuRead, Status: 1, Sort: 3},
			}
			if err := tx.Create(&menus).Error; err != nil {
				return err
			}
		}
		phone := strings.TrimSpace(os.Getenv("HA_ADMIN_PHONE"))
		password := os.Getenv("HA_ADMIN_PASSWORD")
		if phone == "" && password == "" {
			return nil
		}
		if phone == "" || len(phone) > 20 || len(password) < 12 || len(password) > 256 || strings.TrimSpace(password) == "" {
			return errors.New("set both HA_ADMIN_PHONE and HA_ADMIN_PASSWORD (12 to 256 bytes)")
		}
		var user entity.User
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("role_id = 1").Order("id").First(&user).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			user = entity.User{Name: "superAdmin12", NickName: "超级管理员", RoleId: 1, Status: 1}
		} else if err != nil {
			return err
		} else if user.Phone != "" || user.Name != "superAdmin12" || user.Status != 1 {
			return nil
		}
		user.Phone = phone
		user.Password = gm.EncryptPasswd(user.Name, password)
		user.PwdUpdatedAt = time.Now()
		user.Token = ""
		return tx.Save(&user).Error
	})
}
