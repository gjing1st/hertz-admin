package service

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/gjing1st/hertz-admin/internal/apiserver/model/entity"
	"github.com/gjing1st/hertz-admin/internal/apiserver/model/request"
	"github.com/gjing1st/hertz-admin/internal/apiserver/store"
	"github.com/gjing1st/hertz-admin/pkg/errcode"
	driver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func TestMySQL(t *testing.T) {
	dsn := os.Getenv("HA_TEST_DSN")
	if dsn == "" {
		t.Skip("set HA_TEST_DSN for an isolated ha_test database")
	}
	cfg, err := driver.ParseDSN(dsn)
	if err != nil || cfg.DBName != "ha_test" {
		t.Fatal("HA_TEST_DSN must select ha_test")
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
	old := store.DB
	store.DB = db
	defer func() { store.DB = old }()
	if err = db.AutoMigrate(&entity.User{}, &entity.Config{}); err != nil {
		t.Fatal(err)
	}
	suffix := fmt.Sprint(time.Now().UnixNano())
	key := "test-" + suffix
	phone := suffix
	defer db.Unscoped().Where("phone = ?", phone).Delete(&entity.User{})
	defer db.Unscoped().Where("name = ?", key).Delete(&entity.Config{})
	var cs ConfigService
	var us UserService
	reg := &request.UserRegister{Username: key, Phone: phone, Password: "sample"}
	t.Run("config", func(t *testing.T) {
		if v, err := cs.GetValueStr(key); v != "" || err != nil {
			t.Fatal(v, err)
		}
		var n int64
		if err := db.Where("name = ?", key).Model(&entity.Config{}).Count(&n).Error; err != nil || n != 0 {
			t.Fatal(n, err)
		}
		for _, v := range []string{"one", "one", "two"} {
			if err := cs.SetValue(key, v); err != nil {
				t.Fatal(err)
			}
			gCache.Remove(configPrefix + key)
			if got, err := cs.GetValueStr(key); err != nil || got != v {
				t.Fatal(got, err)
			}
		}
		var wg sync.WaitGroup
		for i := range 8 {
			wg.Go(func() {
				if err := cs.SetValue(key, fmt.Sprint(i)); err != nil {
					t.Error(err)
				}
			})
		}
		wg.Wait()
		var rows []entity.Config
		if err := db.Where("name = ?", key).Find(&rows).Error; err != nil || len(rows) != 1 {
			t.Fatal(len(rows), err)
		}
		if got, err := cs.GetValueStr(key); err != nil || got != rows[0].Value {
			t.Fatal(got, err)
		}
	})
	t.Run("registration", func(t *testing.T) {
		results := make(chan error, 8)
		for range cap(results) {
			go func() { results <- us.Register(reg) }()
		}
		success := 0
		for range cap(results) {
			err := <-results
			if err == nil {
				success++
			} else if !errors.Is(err, errcode.UserNameExist) {
				t.Error(err)
			}
		}
		if success != 1 {
			t.Fatalf("registered %d times", success)
		}
		if _, err := userDB.Create(nil, &entity.User{Name: key, Phone: phone}); !errors.Is(err, errcode.UserNameExist) {
			t.Fatal(err)
		}
		var list request.UserList
		list.Keyword = key
		list.Page = 1
		list.PageSize = 1
		if rows, n, err := userDB.List(&list); err != nil || n != 1 || len(rows) != 1 {
			t.Fatal(n, err)
		}
	})
	t.Run("login", func(t *testing.T) {
		req := &request.UserLogin{Phone: phone, Password: "wrong"}
		if _, err := us.Login(req); !errors.Is(err, errcode.PasswordErr) {
			t.Fatal(err)
		}
		req.Password = reg.Password
		first, err := us.Login(req)
		if err != nil {
			t.Fatal(err)
		}
		second, err := us.Login(req)
		if err != nil {
			t.Fatal(err)
		}
		tokens := TokenService{}
		defer tokens.RemoveToken(second.Token)
		if _, err = tokens.GetInfo(first.Token); !errors.Is(err, errcode.TokenExpired) {
			t.Fatal(err)
		}
		if data, err := tokens.GetInfo(second.Token); err != nil || data.Id != second.ID {
			t.Fatal(data, err)
		}
	})
	t.Run("password change", func(t *testing.T) {
		req := &request.ChangePasswd{OldPassword: reg.Password, NewPassword: "changed"}
		if err := us.ChangePasswd(req, key, 2); !errors.Is(err, errcode.UserNotFound) {
			t.Fatal(err)
		}
		if err := us.ChangePasswd(req, key, 1); err != nil {
			t.Fatal(err)
		}
		if _, err := us.Login(&request.UserLogin{Phone: phone, Password: reg.Password}); !errors.Is(err, errcode.PasswordErr) {
			t.Fatal(err)
		}
		res, err := us.Login(&request.UserLogin{Phone: phone, Password: req.NewPassword})
		if err != nil {
			t.Fatal(err)
		}
		TokenService{}.RemoveToken(res.Token)
	})
	t.Run("database errors", func(t *testing.T) {
		before, err := cs.GetValueStr(key)
		if err != nil {
			t.Fatal(err)
		}
		tx := db.Begin()
		if err := tx.Rollback().Error; err != nil {
			t.Fatal(err)
		}
		store.DB = tx
		defer func() { store.DB = db }()
		if err := us.Register(reg); !errors.Is(err, errcode.DBFindErr) {
			t.Fatal(err)
		}
		if _, _, err := userDB.List(&request.UserList{}); !errors.Is(err, errcode.DBFindErr) {
			t.Fatal(err)
		}
		if err = cs.SetValue(key, "failed"); !errors.Is(err, errcode.DBUpdateErr) {
			t.Fatal(err)
		}
		if got, err := cs.GetValueStr(key); err != nil || got != before {
			t.Fatal(got, err)
		}
		gCache.Remove(configPrefix + key)
		if _, err = cs.GetValueStr(key); !errors.Is(err, errcode.DBFindErr) {
			t.Fatal(err)
		}
	})
	t.Run("disabled config", func(t *testing.T) {
		if err := db.Model(&entity.Config{}).Where("name = ?", key).Update("status", 2).Error; err != nil {
			t.Fatal(err)
		}
		if err := cs.SetValue(key, "hidden"); err != nil {
			t.Fatal(err)
		}
		if got, err := cs.GetValueStr(key); got != "" || err != nil {
			t.Fatal(got, err)
		}
	})
}
