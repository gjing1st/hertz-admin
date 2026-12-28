package database

import (
	"errors"

	"github.com/gjing1st/hertz-admin/internal/apiserver/model/dict"
	"github.com/gjing1st/hertz-admin/internal/apiserver/model/entity"
	"github.com/gjing1st/hertz-admin/internal/apiserver/store"
	"github.com/gjing1st/hertz-admin/internal/pkg/functions"
	errcode "github.com/gjing1st/hertz-admin/pkg/errcode"
	"github.com/gjing1st/hertz-admin/pkg/utils"
	log "github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ConfigDB struct {
}

func (ConfigDB) GetValue(k string) (string, error) {
	var conf entity.Config
	err := store.DB.Where("name = ? AND status = ?", k, dict.StatusEnable).First(&conf).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	if err != nil {
		functions.AddErrLog(log.Fields{"err": err, "msg": "查询配置失败"})
		return "", errcode.DBFindErr
	}
	return conf.Value, nil
}

// SetValue updates the value without changing visibility of an existing key.
func (ConfigDB) SetValue(k string, v any) error {
	conf := entity.Config{Name: k, Value: utils.String(v), Status: dict.StatusEnable}
	err := store.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "name"}},
		DoUpdates: clause.AssignmentColumns([]string{"value", "updated_at"}),
	}).Create(&conf).Error
	if err != nil {
		functions.AddErrLog(log.Fields{"err": err, "msg": "保存配置失败"})
		return errcode.DBUpdateErr
	}
	return nil
}

func (cs ConfigDB) TruncateTable(tx *gorm.DB) (errCode error) {
	if tx == nil {
		tx = store.DB
	}
	err := tx.Exec("TRUNCATE TABLE " + entity.Config{}.TableName()).Error
	if err != nil {
		functions.AddErrLog(log.Fields{"err": err, "msg": "清空配置失败"})
		return errcode.DBDeleteErr
	}
	return
}
