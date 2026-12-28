package cache

import (
	"errors"
	"time"

	"github.com/gjing1st/hertz-admin/internal/apiserver/store"
	"github.com/gjing1st/hertz-admin/internal/pkg/functions"
	"github.com/gjing1st/hertz-admin/pkg/errcode"
	"github.com/gjing1st/hertz-admin/pkg/utils"
	log "github.com/sirupsen/logrus"
)

type Cache struct {
}

func (cc *Cache) GetValueStr(k interface{}) (v string, errCode error) {
	value, err := cc.Get(k)
	if err != nil || value == nil {
		return "", err
	}
	return utils.String(value), nil
}

func (cc *Cache) RemoveSet(k, v interface{}) (errCode error) {
	err := store.GC.SetWithExpire(k, v, time.Hour*8)
	if err != nil {
		store.GC.Remove(k)
		functions.AddErrLog(log.Fields{"err": err, "msg": "缓存写入失败"})
		errCode = errcode.SysCacheSetErr
	}
	return
}

func (cc *Cache) Get(k interface{}) (v interface{}, errCode error) {
	value, err := store.GC.Get(k)
	if errors.Is(err, errcode.ErrKeyNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, errcode.SysCacheGetErr
	}
	return value, nil
}

func (cc *Cache) Remove(k interface{}) bool {
	return store.GC.Remove(k)
}
