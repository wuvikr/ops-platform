package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersTableHasRoleColumnWithViewerDefault(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	columns, err := schema.Columns(ctx, "users")
	if err != nil {
		t.Fatal(err)
	}

	var found *db.ColumnInfo
	for i := range columns {
		if columns[i].Name == "role" {
			found = &columns[i]
			break
		}
	}
	if found == nil {
		t.Fatalf("users has no role column: %+v", columns)
	}
	if found.Type != "character varying(255)" {
		t.Errorf("role column type = %q, want character varying(255)", found.Type)
	}
	if found.Nullable {
		t.Error("role column is nullable, want NOT NULL")
	}
	if found.Default == nil {
		t.Error("role column has no default, want viewer")
	}
	if found.AutoIncrement {
		t.Error("role column is auto-increment, want plain enum column")
	}

	// 不指定 role 的插入（模拟迁移前的旧写入路径）应由数据库默认值补成 viewer。
	if err := db.Table("users").Insert(ctx, db.Values{
		"name":     "老用户",
		"email":    "legacy@example.com",
		"password": "hashed-password",
	}); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("users", db.Values{
		"email": "legacy@example.com",
		"role":  "viewer",
	})
}

func TestUserModelCreateWithZeroRoleGetsViewerDefault(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	user := models.User{
		Name:     "默认角色用户",
		Email:    "default-role@example.com",
		Password: "hashed-password",
	}
	if err := model.Create(ctx, &user); err != nil {
		t.Fatal(err)
	}
	if user.Role != models.RoleViewer {
		t.Errorf("created user role = %q, want %q", user.Role, models.RoleViewer)
	}
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "role": "viewer"})
}

func TestUserFactoryDefaultsToViewerAndAdminStateSetsAdmin(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	viewer := client.Create(factories.User)
	if viewer.Role != models.RoleViewer {
		t.Errorf("factory default role = %q, want %q", viewer.Role, models.RoleViewer)
	}
	client.AssertDatabaseHas("users", db.Values{"id": viewer.ID, "role": "viewer"})

	admin := client.Create(factories.User.State(factories.Admin))
	if admin.Role != models.RoleAdmin {
		t.Errorf("Admin state role = %q, want %q", admin.Role, models.RoleAdmin)
	}
	client.AssertDatabaseHas("users", db.Values{"id": admin.ID, "role": "admin"})

	loaded, err := model.Find[models.User](ctx, admin.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Role != models.RoleAdmin {
		t.Errorf("admin role read back as %q, want %q", loaded.Role, models.RoleAdmin)
	}
}

func TestUserDatabaseAcceptsEveryDeclaredRole(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	roles := []models.UserRole{models.RoleAdmin, models.RoleViewer}
	for _, role := range roles {
		user := client.Create(factories.User, func(user *models.User) {
			user.Role = role
		})
		client.AssertDatabaseHas("users", db.Values{"id": user.ID, "role": string(role)})

		loaded, err := model.Find[models.User](ctx, user.ID)
		if err != nil {
			t.Fatal(err)
		}
		if loaded.Role != role {
			t.Errorf("role read back as %q, want %q", loaded.Role, role)
		}
	}

	client.AssertDatabaseCount("users", len(roles))
}

func TestUserDatabaseRejectsUnknownRole(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	user := client.Make(factories.User, func(user *models.User) {
		user.Role = models.UserRole("owner")
	})

	err := model.Create(ctx, &user)
	if err == nil {
		t.Fatal("a user with role \"owner\" was inserted, want the role check constraint to reject it")
	}
	if got := db.FailureOf(err); got != db.CheckViolation {
		t.Fatalf("unknown role failed as %v (%v), want a check violation", got, err)
	}
	if !strings.Contains(err.Error(), "users_role_check") {
		t.Errorf("unknown role error %q does not name the role check constraint", err)
	}
	client.AssertDatabaseCount("users", 0)
}
