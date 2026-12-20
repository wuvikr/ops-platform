package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Admin Admin
}

// Admin 是 admin seeder 创建首个管理员账号所需的引导配置。
type Admin struct {
	Email    string
	Password string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Admin: Admin{
			Email:    env.String("ADMIN_EMAIL"),
			Password: env.String("ADMIN_PASSWORD"),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
