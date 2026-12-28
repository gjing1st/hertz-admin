package cache

import (
	"testing"
	"time"

	"github.com/gjing1st/hertz-admin/internal/apiserver/store"
)

func TestCache(t *testing.T) {
	var c Cache
	for _, val := range []string{"one", "two"} {
		if err := c.RemoveSet("k", val); err != nil {
			t.Fatal(err)
		}
		if got, err := c.GetValueStr("k"); err != nil || got != val {
			t.Fatalf("got %q, %v", got, err)
		}
	}
	if !c.Remove("k") {
		t.Fatal("missing key")
	}
	if v, err := c.Get("k"); err != nil || v != nil {
		t.Fatalf("removed: %v %v", v, err)
	}
	if err := store.GC.SetWithExpire("expired", 1, -time.Second); err != nil {
		t.Fatal(err)
	}
	if v, err := c.Get("expired"); err != nil || v != nil {
		t.Fatalf("expired: %v %v", v, err)
	}
}
