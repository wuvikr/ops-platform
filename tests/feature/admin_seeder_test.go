package feature_test

import (
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/database/seeders"
	"app/models"
	"app/tests"
)

func adminSeeder(t *testing.T) laravel.Seeder {
	t.Helper()

	for _, seeder := range seeders.All {
		if seeder.Name == "admin" {
			return seeder
		}
	}
	t.Fatal("seeders.All 中没有名为 admin 的 seeder")

	return laravel.Seeder{}
}

func TestAdminSeederCreatesHashedAdminIdempotently(t *testing.T) {
	const (
		email    = "Admin@Example.com"
		password = "initial-admin-password"
	)

	client := tests.New(t, laraveltest.Env(map[string]string{
		"ADMIN_EMAIL":    email,
		"ADMIN_PASSWORD": password,
	}))
	ctx := client.Context()

	adminSeeder(t)
	client.Seed("admin")

	users, err := model.Query[models.User]().WhereEq("email", "admin@example.com").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 1 {
		t.Fatalf("db:seed admin created %d users, want 1", len(users))
	}
	created := users[0]
	if created.Name != "管理员" {
		t.Errorf("created admin name = %q, want 管理员", created.Name)
	}
	if created.Role != models.RoleAdmin {
		t.Errorf("created admin role = %q, want %q", created.Role, models.RoleAdmin)
	}
	if created.Password == password {
		t.Fatal("管理员密码以明文存储，应当只保存哈希")
	}
	if !hash.Check(password, created.Password) {
		t.Error("存储的密码哈希无法通过原始密码校验")
	}
	if hash.Check("wrong-password", created.Password) {
		t.Error("存储的密码哈希通过了错误密码校验")
	}

	// 重复执行：不报错、不重复创建、不覆盖已有密码与角色。
	client.Seed("admin")

	users, err = model.Query[models.User]().WhereEq("email", "admin@example.com").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 1 {
		t.Fatalf("重复执行 db:seed admin 后有 %d 个管理员，want 1", len(users))
	}
	again := users[0]
	if again.ID != created.ID || again.Password != created.Password || again.Role != created.Role ||
		!again.UpdatedAt.Equal(created.UpdatedAt) {
		t.Errorf("重复执行 admin seeder 改动了已有账号: before=%+v after=%+v", created, again)
	}
	client.AssertDatabaseCount("users", 1)
}

func TestAdminSeederDoesNotOverwriteExistingAccountPassword(t *testing.T) {
	const email = "existing-admin@example.com"

	client := tests.New(t, laraveltest.Env(map[string]string{
		"ADMIN_EMAIL":    email,
		"ADMIN_PASSWORD": "seed-attempt-password",
	}))
	ctx := client.Context()

	originalHash, err := hash.Make(ctx, "original-password")
	if err != nil {
		t.Fatal(err)
	}
	existing := client.Create(factories.User.State(factories.Admin), func(user *models.User) {
		user.Email = email
		user.Password = originalHash
	})

	client.Seed("admin")

	client.AssertDatabaseCount("users", 1)
	loaded, err := model.Find[models.User](ctx, existing.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Password != originalHash {
		t.Error("admin seeder 覆盖了已存在账号的密码哈希")
	}
	if !hash.Check("original-password", loaded.Password) {
		t.Error("已存在账号的原始密码不再能通过校验")
	}
	if hash.Check("seed-attempt-password", loaded.Password) {
		t.Error("已存在账号的密码被环境变量中的密码替换")
	}
	if loaded.Role != models.RoleAdmin {
		t.Errorf("已存在管理员角色 = %q, want %q", loaded.Role, models.RoleAdmin)
	}
}

func TestAdminSeederFailsWhenEnvMissing(t *testing.T) {
	t.Run("both variables missing", func(t *testing.T) {
		client := tests.New(t, laraveltest.Env(map[string]string{
			"ADMIN_EMAIL":    "",
			"ADMIN_PASSWORD": "",
		}))

		err := adminSeeder(t).Run(client.Context())
		if err == nil {
			t.Fatal("缺少 ADMIN_EMAIL 和 ADMIN_PASSWORD 时 admin seeder 成功了，want 明确报错")
		}
		for _, name := range []string{"ADMIN_EMAIL", "ADMIN_PASSWORD"} {
			if !strings.Contains(err.Error(), name) {
				t.Errorf("错误信息 %q 没有提到缺失的 %s", err, name)
			}
		}
		client.AssertDatabaseCount("users", 0)
	})

	t.Run("email missing", func(t *testing.T) {
		client := tests.New(t, laraveltest.Env(map[string]string{
			"ADMIN_EMAIL":    "",
			"ADMIN_PASSWORD": "some-password",
		}))

		err := adminSeeder(t).Run(client.Context())
		if err == nil {
			t.Fatal("缺少 ADMIN_EMAIL 时 admin seeder 成功了，want 明确报错")
		}
		if !strings.Contains(err.Error(), "ADMIN_EMAIL") {
			t.Errorf("错误信息 %q 没有提到缺失的 ADMIN_EMAIL", err)
		}
		if strings.Contains(err.Error(), "ADMIN_PASSWORD") {
			t.Errorf("错误信息 %q 误报了未缺失的 ADMIN_PASSWORD", err)
		}
		client.AssertDatabaseCount("users", 0)
	})

	t.Run("password missing", func(t *testing.T) {
		client := tests.New(t, laraveltest.Env(map[string]string{
			"ADMIN_EMAIL":    "admin@example.com",
			"ADMIN_PASSWORD": "",
		}))

		err := adminSeeder(t).Run(client.Context())
		if err == nil {
			t.Fatal("缺少 ADMIN_PASSWORD 时 admin seeder 成功了，want 明确报错")
		}
		if !strings.Contains(err.Error(), "ADMIN_PASSWORD") {
			t.Errorf("错误信息 %q 没有提到缺失的 ADMIN_PASSWORD", err)
		}
		if strings.Contains(err.Error(), "ADMIN_EMAIL") {
			t.Errorf("错误信息 %q 误报了未缺失的 ADMIN_EMAIL", err)
		}
		client.AssertDatabaseCount("users", 0)
	})
}
