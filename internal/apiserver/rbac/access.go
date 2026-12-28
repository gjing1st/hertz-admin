package rbac

import (
	"errors"
	"slices"
	"strings"

	"github.com/gjing1st/hertz-admin/internal/apiserver/model/entity"
	"github.com/gjing1st/hertz-admin/pkg/errcode"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Access struct {
	DB    *gorm.DB
	Actor Actor
}

// Serialize policy mutations on the built-in role and recheck the session
// inside the same transaction as the write.
func Mutate(db *gorm.DB, id uint, token, key string, fn func(Access) error) error {
	err := db.Transaction(func(tx *gorm.DB) error {
		var lock Role
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&lock, 1).Error; err != nil {
			return err
		}
		actor, err := Session(tx, id, token)
		if err != nil {
			return err
		}
		if !actor.Allows(key) {
			return errcode.HaUserForbidden
		}
		return fn(Access{tx, actor})
	})
	if err == nil {
		return nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return errcode.ResourceMissing
	}
	if errcode.IsDuplicateKeyError(err) {
		return errcode.ResourceConflict
	}
	if code, ok := errors.AsType[errcode.Err](err); ok {
		return code
	}
	return errcode.DBUpdateErr
}

func (a Access) Roles() ([]Role, error) {
	roles := []Role{{Name: "普通用户", Status: 1, Permissions: []string{}}}
	var rows []Role
	if err := a.DB.Order("id").Find(&rows).Error; err != nil {
		return nil, errcode.DBFindErr
	}
	return append(roles, rows...), nil
}

func (a Access) SaveRole(id int, r *Role) error {
	if id == 1 || id == 2 {
		return errcode.HaUserForbidden
	}
	r.ID = id
	r.Name = strings.TrimSpace(r.Name)
	if !validText(r.Name, 64) || r.Name == "普通用户" || !validStatus(r.Status) {
		return errcode.HaSysParamErr
	}
	seen := map[string]bool{}
	for _, p := range r.Permissions {
		if seen[p] || !slices.Contains(assignable, p) {
			return errcode.HaSysParamErr
		}
		seen[p] = true
	}
	if r.Permissions == nil {
		r.Permissions = []string{}
	}
	if id == 0 {
		return a.DB.Create(r).Error
	}
	if err := a.DB.First(&Role{}, id).Error; err != nil {
		return err
	}
	if r.Status == 2 {
		if err := a.DB.Model(&entity.User{}).Where("role_id = ?", id).Update("token", "").Error; err != nil {
			return err
		}
	}
	return a.DB.Save(r).Error
}

func (a Access) DeleteRole(id int) error {
	if id <= 2 {
		return errcode.HaUserForbidden
	}
	var n int64
	if err := a.DB.Model(&entity.User{}).Where("role_id = ?", id).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return errcode.ResourceConflict
	}
	return remove(a.DB, &Role{}, id)
}

func remove(db *gorm.DB, model any, id int) error {
	result := db.Delete(model, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errcode.ResourceMissing
	}
	return nil
}

func (a Access) Menus(all bool) ([]*Menu, error) {
	var rows []*Menu
	if err := a.DB.Order("sort,id").Find(&rows).Error; err != nil {
		return nil, errcode.DBFindErr
	}
	return tree(rows, a.Actor, all), nil
}

// Build from roots only. Hidden parents hide their entire subtree.
func tree(rows []*Menu, actor Actor, all bool) []*Menu {
	byParent := map[int][]*Menu{}
	for _, m := range rows {
		if all || (m.Status == 1 && actor.Allows(m.Permission)) {
			byParent[m.ParentID] = append(byParent[m.ParentID], m)
		}
	}
	var build func(int) []*Menu
	build = func(parent int) []*Menu {
		out := []*Menu{}
		for _, m := range byParent[parent] {
			node := *m
			node.Children = build(m.ID)
			if all || node.Path != "" || len(node.Children) > 0 {
				out = append(out, &node)
			}
		}
		return out
	}
	return build(0)
}

func (a Access) SaveMenu(id int, m *Menu) error {
	m.ID = id
	m.Children = nil
	m.Name = strings.TrimSpace(m.Name)
	if !validText(m.Name, 64) || m.ParentID < 0 || !validStatus(m.Status) || len(m.Path) > 255 ||
		(m.Path != "" && (!strings.HasPrefix(m.Path, "/") || strings.HasPrefix(m.Path, "//") || strings.ContainsAny(m.Path, "\\\r\n\t"))) ||
		(m.Permission != "" && !slices.Contains(Permissions(), m.Permission)) {
		return errcode.HaSysParamErr
	}
	if id != 0 {
		if err := a.DB.First(&Menu{}, id).Error; err != nil {
			return err
		}
	}
	seen := map[int]bool{id: true}
	for parent := m.ParentID; parent != 0; {
		if seen[parent] {
			return errcode.HaSysParamErr
		}
		seen[parent] = true
		var p Menu
		if err := a.DB.First(&p, parent).Error; err != nil {
			return err
		}
		parent = p.ParentID
	}
	if id == 0 {
		return a.DB.Create(m).Error
	}
	return a.DB.Save(m).Error
}

func (a Access) DeleteMenu(id int) error {
	var n int64
	if err := a.DB.Model(&Menu{}).Where("parent_id = ?", id).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return errcode.ResourceConflict
	}
	return remove(a.DB, &Menu{}, id)
}
