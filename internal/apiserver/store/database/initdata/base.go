// Path: internal/apiserver/store/database/system
// FileName: base.go
// Created by bestTeam
// Author: GJing
// Date: 2022/10/31$ 18:20$

package initdata

import (
	"errors"

	"github.com/gjing1st/hertz-admin/internal/apiserver/model/entity"
	"github.com/gjing1st/hertz-admin/internal/apiserver/rbac"
	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

// PreflightUserPhones checks historical MySQL tables before any AutoMigrate DDL.
// Only the original bootstrap account may start with an empty phone.
func PreflightUserPhones(db *gorm.DB, table string) error {
	if !db.Migrator().HasTable(table) {
		return nil
	}
	users := db.Table(table)
	if !db.Migrator().HasColumn(table, "phone") {
		var count int64
		if err := users.Where("NOT (name = ? AND role_id = 1 AND deleted_at = 0) OR role_id IS NULL", "superAdmin12").Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return errors.New("legacy user table has no phone column: follow docs/v1.3.0.md before upgrading")
		}
		var total int64
		if err := db.Table(table).Count(&total).Error; err != nil {
			return err
		}
		if total > 1 {
			return errors.New("multiple legacy administrators require distinct phone numbers: see docs/v1.3.0.md")
		}
		return nil
	}
	var invalid int64
	if err := users.Where("phone IS NULL OR (TRIM(phone) = '' AND NOT (name = ? AND role_id = 1 AND deleted_at = 0))", "superAdmin12").Count(&invalid).Error; err != nil {
		return err
	}
	if invalid > 0 {
		return errors.New("missing user phone numbers: follow docs/v1.3.0.md")
	}
	var duplicate []int
	if err := db.Table(table).Select("1").Group("phone").Having("COUNT(*) > 1").Limit(1).Scan(&duplicate).Error; err != nil {
		return err
	}
	if len(duplicate) > 0 {
		return errors.New("duplicate user phone numbers: follow docs/v1.3.0.md")
	}
	return nil
}

// RegisterTables
// @description: 注册数据库表专用。每次启动程序以entity实体为准，比对数据库表进行创建新增修改字段。
// @param: db *gorm.DB
// @author: GJing
// @email: gjing1st@gmail.com
// @date: 2022/10/11 17:00
// @success:
func RegisterTables(db *gorm.DB) {
	if err := PreflightUserPhones(db, entity.User{}.TableName()); err != nil {
		log.WithError(err).Panic("用户表迁移检查失败")
	}
	err := db.Set("gorm:table_options", "ENGINE=InnoDB").AutoMigrate(
		//系统模块表
		entity.Config{},
		entity.User{},
		entity.SysLog{},
		rbac.Role{}, rbac.Menu{},
	)
	if err != nil {
		log.WithFields(log.Fields{"err": err.Error()}).Panic("注册数据库表失败")
	}

}

// InitData
// @description: 对数据库表和表数据进行初始化
// @param:
// @author: GJing
// @email: gjing1st@gmail.com
// @date: 2022/10/31 23:45
// @success:
func InitData(db *gorm.DB) {
	// 初始化表
	RegisterTables(db)
	//初始化表数据
	err := SeedAccess(db)
	if err != nil {
		log.WithFields(log.Fields{"err": err.Error()}).Panic("初始表数据失败")
	}
}
