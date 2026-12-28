package service

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/gjing1st/hertz-admin/internal/apiserver/model/dict"
	"github.com/gjing1st/hertz-admin/internal/apiserver/model/response"
	"github.com/gjing1st/hertz-admin/internal/apiserver/store/cache"
	"github.com/gjing1st/hertz-admin/internal/apiserver/store/database"
	"github.com/gjing1st/hertz-admin/internal/pkg/functions"
	"github.com/gjing1st/hertz-admin/pkg/errcode"
	"github.com/gjing1st/hertz-admin/pkg/utils"
	"github.com/gjing1st/hertz-admin/version"
	log "github.com/sirupsen/logrus"
)

type ConfigService struct {
}

var (
	gCache   = cache.Cache{}
	configDB = database.ConfigDB{}
)

// Serialize cache fills and writes across service instances within this process.
var configMu sync.Mutex

const configPrefix = "config:"

func (*ConfigService) GetValueStr(k string) (string, error) {
	configMu.Lock()
	defer configMu.Unlock()
	key := configPrefix + k
	if v, err := gCache.Get(key); err == nil && v != nil {
		return utils.String(v), nil
	}
	v, err := configDB.GetValue(k)
	if err != nil {
		return "", err
	}
	if v != "" {
		_ = gCache.RemoveSet(key, v)
	}
	return v, nil
}

func (cs *ConfigService) GetInitStep() (res response.InitStepValue, errCode error) {
	v, errCode1 := cs.GetValueStr(dict.ConfigInitStep)
	if errCode1 != nil {
		errCode = errCode1
		return
	}
	if v == "" {
		return res, nil
	}
	err := json.Unmarshal([]byte(v), &res)
	if err != nil {
		functions.AddErrLog(log.Fields{"msg": "初始化步骤值转json错误", "err": err, "data": v, "v": res})
		errCode = errcode.HaSysJsonUnMarshalErr
		return
	}
	return
}

func (*ConfigService) SetValue(k string, v any) error {
	configMu.Lock()
	defer configMu.Unlock()
	value := utils.String(v)
	if err := configDB.SetValue(k, value); err != nil {
		return err
	}
	// Reload on demand so disabled or soft-deleted rows stay invisible.
	gCache.Remove(configPrefix + k)
	return nil
}

var processStarted = time.Now()

func (cs *ConfigService) GetRunDate() (res response.SysRunDate, errCode error) {
	v, errCode1 := cs.GetValueStr(dict.ConfigSysBreakDate)
	if errCode1 != nil {
		errCode = errCode1
		return
	}

	breakTime := processStarted
	if v != "" {
		var err error
		breakTime, err = time.ParseInLocation(time.DateTime, v, time.Local)
		if err != nil {
			errCode = errcode.SysTimeParseErr
			functions.AddErrLog(log.Fields{"msg": "breakTime时间转换出错", "err": err, "time": v})
			return
		}

	}
	d := time.Since(breakTime)

	h := d / time.Hour //相差的小时数
	res.Minute = int(d % time.Hour / time.Minute)
	res.Hour = int(h % 24)
	res.Day = int(h / 24)
	return
}

func (cs *ConfigService) VersionInfo() version.Info {
	return version.Get()
}
