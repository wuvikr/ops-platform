package factories

import (
	"fmt"

	"go.laravel.com/factory"

	"app/models"
)

var Host = factory.New(func(fake *factory.Faker) models.Host {
	return models.Host{
		Hostname:     fake.Unique().Slug() + ".example.com",
		IP:           hostIP(fake.Unique().Number(1, 762)),
		Status:       models.HostStatusOnline,
		Environment:  models.HostEnvironmentDev,
		OS:           new(fake.Pick("Ubuntu 24.04", "Debian 12", "Rocky Linux 9")),
		Owner:        new(fake.Name()),
		BusinessLine: new(fake.Pick("电商", "支付", "搜索")),
		Notes:        new(fake.Sentence()),
	}
})

func HostOffline(_ *factory.Faker, host *models.Host) {
	host.Status = models.HostStatusOffline
}

func HostProd(_ *factory.Faker, host *models.Host) {
	host.Environment = models.HostEnvironmentProd
}

// hostIP 把 1..762 分散到 RFC 5737 的三个文档用 /24 网段，让每台主机都拿到
// 一个合法且互不重复的 IPv4 地址。
func hostIP(n int) string {
	prefixes := [...]string{"192.0.2", "198.51.100", "203.0.113"}

	return fmt.Sprintf("%s.%d", prefixes[(n-1)/254], (n-1)%254+1)
}
