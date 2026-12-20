package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

// Show 渲染后台首页；应用层接入主机管理后，这里会改为跳转到主机列表。
func Show(r *web.Request) *web.Response {
	return inertia.Render("Home", inertia.Props{})
}
