package service_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gjing1st/hertz-admin/internal/apiserver/store/database"
	"github.com/gjing1st/hertz-admin/pkg/errcode"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/gjing1st/hertz-admin/internal/apiserver/model/entity"

	v1 "github.com/gjing1st/hertz-admin/internal/apiserver/router/v1"
	"github.com/gjing1st/hertz-admin/internal/apiserver/store"
	"github.com/gjing1st/hertz-admin/internal/apiserver/store/database/initdata"
	driver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func TestAccessHTTP(t *testing.T) {
	dsn := os.Getenv("HA_TEST_DSN")
	if dsn == "" {
		t.Skip("requires an isolated ha_test MySQL database")
	}
	cfg, err := driver.ParseDSN(dsn)
	if err != nil || cfg.DBName != "ha_test" {
		t.Fatal("use ha_test only")
	}
	db, err := gorm.Open(mysql.Open(dsn))
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	// Use a private fixture table, including an archived user that also occupies a unique key.
	table := fmt.Sprintf("legacy_phone_%d", time.Now().UnixNano())
	if err := db.Exec("CREATE TABLE " + table + " (name varchar(64),role_id int, deleted_at bigint)").Error; err != nil {
		t.Fatal(err)
	}
	defer db.Migrator().DropTable(table)
	if err := db.Exec("INSERT INTO " + table + " VALUES ('superAdmin12',1,0)").Error; err != nil {
		t.Fatal(err)
	}
	if err := initdata.PreflightUserPhones(db, table); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO " + table + " VALUES ('archived',0,1)").Error; err != nil {
		t.Fatal(err)
	}
	if err := initdata.PreflightUserPhones(db, table); err == nil {
		t.Fatal("missing legacy phone column accepted")
	}
	if err := db.Exec("ALTER TABLE " + table + " ADD phone varchar(20) NOT NULL DEFAULT '123'").Error; err != nil {
		t.Fatal(err)
	}
	if err := initdata.PreflightUserPhones(db, table); err == nil {
		t.Fatal("duplicate phones accepted")
	}
	if err := db.Exec("UPDATE " + table + " SET phone='' WHERE role_id=1").Error; err != nil {
		t.Fatal(err)
	}
	if err := initdata.PreflightUserPhones(db, table); err != nil {
		t.Fatal(err)
	}
	initdata.RegisterTables(db)
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()
	old := store.DB
	store.DB = tx
	defer func() { store.DB = old }()
	// Check an empty installation separately from the legacy upgrade.
	t.Setenv("HA_ADMIN_PHONE", "")
	t.Setenv("HA_ADMIN_PASSWORD", "")
	if err := tx.SavePoint("fresh").Error; err != nil {
		t.Fatal(err)
	}
	if err := initdata.SeedAccess(tx); err != nil {
		t.Fatal(err)
	}
	var count int64
	if err := tx.Model(&entity.User{}).Where("role_id = 1").Count(&count).Error; err != nil || count != 0 {
		t.Fatal("unexpected default administrator", err)
	}
	t.Setenv("HA_ADMIN_PHONE", "13000000001")
	t.Setenv("HA_ADMIN_PASSWORD", "test-password")
	if err := initdata.SeedAccess(tx); err != nil {
		t.Fatal(err)
	}
	if err := tx.Model(&entity.User{}).Where("role_id = 1 AND phone = ?", "13000000001").Count(&count).Error; err != nil || count != 1 {
		t.Fatal("missing bootstrap administrator", err)
	}
	if err := tx.RollbackTo("fresh").Error; err != nil {
		t.Fatal(err)
	}
	// Exercise the upgrade from the old account with no phone.
	if err := tx.Create(&entity.User{Name: "superAdmin12", RoleId: 1, PwdUpdatedAt: time.Now()}).Error; err != nil {
		t.Fatal(err)
	}
	t.Setenv("HA_ADMIN_PHONE", "13000000001")
	t.Setenv("HA_ADMIN_PASSWORD", "test-password")
	if err := initdata.SeedAccess(tx); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HA_ADMIN_PASSWORD", "do-not-overwrite")
	if err := initdata.SeedAccess(tx); err != nil {
		t.Fatal(err)
	}
	h := server.New()
	v1.InitApi(h)
	call := func(method, path, token, body string, status int) string {
		t.Helper()
		c := h.Engine.NewContext()
		c.SetClientIPFunc(func(*app.RequestContext) string { return "127.0.0.1" })
		c.Request.Header.SetMethod(method)
		c.Request.SetRequestURI("/ha/v1/" + path)
		c.Request.Header.Set("Content-Type", "application/json")
		if token != "" {
			c.Request.Header.Set("Authorization", "Bearer "+token)
		}
		c.Request.SetBodyString(body)
		h.ServeHTTP(t.Context(), c)
		var res struct {
			Code int
			Data json.RawMessage
		}
		if err := json.Unmarshal(c.Response.Body(), &res); err != nil || c.Response.StatusCode() != status || (status == 200) != (res.Code == 0) {
			t.Fatalf("%s %s: expected %d, got %d %s", method, path, status, c.Response.StatusCode(), c.Response.Body())
		}
		return string(res.Data)
	}
	login := func(phone, password string) string {
		t.Helper()
		data := call("POST", "user/login", "", fmt.Sprintf(`{"phone":"%s","password":"%s"}`, phone, password), 200)
		var u entity.User
		if err := json.Unmarshal([]byte(data), &u); err != nil || u.Token == "" {
			t.Fatal("missing token", err)
		}
		return u.Token
	}
	id := func(data string) string {
		t.Helper()
		var v struct{ ID int }
		if err := json.Unmarshal([]byte(data), &v); err != nil || v.ID <= 0 {
			t.Fatal(data)
		}
		return fmt.Sprint(v.ID)
	}
	call("GET", "users", "", "", 401)
	call("GET", "sys/status", "", "", 401)
	call("GET", "init/step", "", "", 200)
	root := login("13000000001", "test-password")
	call("GET", "sys/run", root, "", 200)
	call("GET", "sys/status", root, "", 200)
	call("GET", "permissions", root, "", 200)
	call("GET", "roles", root, "", 200)
	call("DELETE", "roles/1", root, "", 403)
	call("POST", "roles", root, `{"name":"invalid","status":1,"permissions":["role:write"]}`, 400)
	role := `{"name":"reader","status":1,"permissions":["user:read"]}`
	rid := id(call("POST", "roles", root, role, 200))
	call("POST", "roles", root, role, 409)
	user := `{"name":"reader","phone":"13000000002","nick_name":"Reader","role_id":` + rid + `,"status":1`
	uid := id(call("POST", "users", root, user+`,"password":"test-password"}`, 200))
	call("DELETE", "roles/"+rid, root, "", 409)
	call("PUT", "roles/"+rid, root, `{"name":"reader","status":1}`, 400)
	call("PUT", "users/"+uid, root, `{"phone":"13000000002","nick_name":"Reader","status":1}`, 400)
	call("PUT", "menus/1", root, `{"name":"group","status":1}`, 400)
	reader := login("13000000002", "test-password")
	stale, err := (database.UserDB{}).GetByPhone("13000000002")
	if err != nil {
		t.Fatal(err)
	}
	call("GET", "me", reader, "", 200)
	call("GET", "users/"+uid, reader, "", 200)
	list := call("GET", "users?keyword=reader&page_size=1", reader, "", 200)
	if strings.Contains(list, "token") || strings.Contains(list, "password") || !strings.Contains(list, `"total":1`) {
		t.Fatal(list)
	}
	call("GET", "users?page=0", reader, "", 400)
	call("POST", "roles", reader, role, 403)
	call("DELETE", "users/"+uid, reader, "", 403)
	call("GET", "menus", reader, "", 403)
	menus := call("GET", "me/menus", reader, "", 200)
	if !strings.Contains(menus, "/users") || strings.Contains(menus, "/roles") {
		t.Fatal(menus)
	}
	call("PUT", "roles/"+rid, root, `{"name":"reader","status":1,"permissions":[]}`, 200)
	call("GET", "users", reader, "", 403)
	if got := call("GET", "me/menus", reader, "", 200); got != "[]" {
		t.Fatal(got)
	}
	call("PUT", "roles/"+rid, root, role, 200)
	call("GET", "users", reader, "", 200)
	call("PUT", "roles/"+rid, root, strings.Replace(role, `"status":1`, `"status":2`, 1), 200)
	call("GET", "me", reader, "", 401)
	call("POST", "user/login", "", `{"phone":"13000000002","password":"test-password"}`, 403)
	call("PUT", "roles/"+rid, root, role, 200)
	reader = login("13000000002", "test-password")
	mid := id(call("POST", "menus", root, `{"name":"group","status":1}`, 200))
	child := id(call("POST", "menus", root, `{"name":"item","status":1,"path":"/item","parent_id":`+mid+`}`, 200))
	call("PUT", "menus/"+mid, root, `{"name":"group","status":1,"permission":"","parent_id":`+child+`}`, 400)
	call("DELETE", "menus/"+mid, root, "", 409)
	call("DELETE", "menus/"+child, root, "", 200)
	call("DELETE", "menus/"+mid, root, "", 200)
	call("PUT", "users/"+uid, root, strings.Replace(user+`}`, `"status":1`, `"status":2`, 1), 200)
	call("GET", "me", reader, "", 401)
	call("POST", "user/login", "", `{"phone":"13000000002","password":"test-password"}`, 403)
	call("PUT", "users/"+uid, root, user+`}`, 200)
	reader = login("13000000002", "test-password")
	call("PUT", "users/"+uid+"/password", root, `{"password":"new-password"}`, 200)
	call("GET", "me", reader, "", 401)
	if err := (database.UserDB{}).UpdateToken(stale, "stale"); !errors.Is(err, errcode.HaUserForbidden) {
		t.Fatal("stale login after password reset", err)
	}
	reader = login("13000000002", "new-password")
	call("PUT", "me/password", reader, `{"old_password":"new-password","password":"third-password"}`, 200)
	call("GET", "me", reader, "", 401)
	call("DELETE", "users/"+uid, root, "", 200)
	call("DELETE", "roles/"+rid, root, "", 200)
	adminInput := `{"name":"admin","phone":"13000000003","nick_name":"Admin","role_id":2,"status":1,"password":"admin-password"}`
	aid := id(call("POST", "users", root, adminInput, 200))
	admin := login("13000000003", "admin-password")
	call("POST", "roles", admin, role, 403)
	call("POST", "users", admin, adminInput, 403)
	call("DELETE", "users/"+aid, admin, "", 403)
	call("POST", "user/register", "", `{"phone":"13000000004","username":"ordinary","password":"user-password","role_id":1}`, 200)
	ordinary := login("13000000004", "user-password")
	call("GET", "users", ordinary, "", 403)
	oid := id(call("GET", "me", ordinary, "", 200))
	call("PUT", "users/"+oid, admin, `{"role_id":1,"nick_name":"test","phone":"13000000004","status":1}`, 403)
	call("DELETE", "users/"+oid, admin, "", 200)
	call("GET", "me", ordinary, "", 401)
	call("DELETE", "users/"+aid, root, "", 200)
	call("POST", "logout", root, "", 200)
	call("GET", "me", root, "", 401)
}
