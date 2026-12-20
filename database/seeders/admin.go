package seeders

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

func admin(ctx context.Context) error {
	cfg := services.From(ctx).Admin

	var missing []string
	if cfg.Email == "" {
		missing = append(missing, "ADMIN_EMAIL")
	}
	if cfg.Password == "" {
		missing = append(missing, "ADMIN_PASSWORD")
	}
	if len(missing) > 0 {
		return fmt.Errorf("无法创建管理员账号：缺少环境变量 %s", strings.Join(missing, "、"))
	}

	hashed, err := hash.Make(ctx, cfg.Password)
	if err != nil {
		return err
	}

	// 以邮箱为幂等键：已存在的账号保持原样，不覆盖其密码或角色。
	_, _, err = model.FirstOrCreate[models.User](ctx,
		db.Values{"email": strings.ToLower(cfg.Email)},
		db.Values{
			"name":     "管理员",
			"password": hashed,
			"role":     models.RoleAdmin,
		},
	)

	return err
}
