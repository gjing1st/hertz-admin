package controller

import (
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/gjing1st/hertz-admin/internal/apiserver/model/dict"
	"github.com/gjing1st/hertz-admin/internal/apiserver/model/entity"
	"github.com/gjing1st/hertz-admin/internal/apiserver/model/response"
	"github.com/gjing1st/hertz-admin/internal/apiserver/store"
	"github.com/gjing1st/hertz-admin/internal/apiserver/store/database"
	"gorm.io/gorm"
)

type BaseController struct{ record func(entity.SysLog) }

// Capture request fields before Hertz returns the context to its pool.
func (bc BaseController) respond(c *app.RequestContext, content string, data any, err error) {
	result := dict.AdminLogResultOk
	if err != nil {
		result = dict.AdminLogResultFail
		response.Failed(c, err)
	} else {
		response.OkWithData(c, data)
	}
	name, _ := c.Get("username")
	username, _ := name.(string)
	entry := entity.SysLog{ClientIP: c.ClientIP(), Content: content, Username: username, Result: result}
	bc.record(entry)
}

func recordAsync(entry entity.SysLog) {
	// A transaction owns a single connection and must finish logging before commit.
	db := store.DB
	if _, ok := db.Statement.ConnPool.(gorm.TxCommitter); ok {
		_ = database.SysLogDB{}.Create(db, &entry)
		return
	}
	go database.SysLogDB{}.Create(db, &entry)
}
