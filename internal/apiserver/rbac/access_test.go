package rbac

import "testing"

func TestGrantBoundary(t *testing.T) {
	actor := Actor{ID: 1, Role: Role{ID: 5, Status: 1, Permissions: []string{RoleWrite, UserRead, "unknown"}}}
	if !actor.Allows(UserRead) || actor.Allows(RoleWrite) || actor.Allows("unknown") {
		t.Fatal("unexpected grants")
	}
	rows := []*Menu{{ID: 1, Status: 2}, {ID: 2, ParentID: 1, Status: 1, Path: "/hidden"}, {ID: 3, Status: 1, Permission: UserRead, Path: "/users"}}
	if got := tree(rows, actor, false); len(got) != 1 || got[0].ID != 3 {
		t.Fatal(got)
	}
	actor.Role.Status = 2
	if actor.Allows(UserRead) {
		t.Fatal("disabled role")
	}
}
