// Path: internal/apiserver/store/database/system
// FileName: base.go
// Created by bestTeam
// Author: GJing
// Date: 2022/10/31$ 18:20$

package initdata

import (
	"github.com/gjing1st/hertz-admin/internal/apiserver/model/entity"
	"github.com/gjing1st/hertz-admin/internal/apiserver/rbac"
	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

// RegisterTables
// @description: 注册数据库表专用。每次启动程序以entity实体为准，比对数据库表进行创建新增修改字段。
// @param: db *gorm.DB
// @author: GJing
// @email: gjing1st@gmail.com
// @date: 2022/10/11 17:00
// @success:
func RegisterTables(db *gorm.DB) {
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
