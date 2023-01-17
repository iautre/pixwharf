package filesystem

import (
	"github.com/iautre/gowk"
	"github.com/iautre/gowk/conf"
	"github.com/iautre/imgcloud/filesystem/driver"
	"github.com/iautre/imgcloud/filesystem/driver/oss"
	"github.com/iautre/imgcloud/model"
)

func NewFileSystem(dirverKey string) (driver.Handler, error) {
	// dirver := &model.Driver{
	// 	Endpoint: conf.GetString("oss.endpoint"),
	// 	Bucket:   conf.GetString("oss.bucket"),
	// 	Key:      conf.GetString("oss.key"),
	// 	Secret:   conf.GetString("oss.secret"),
	// }
	//多种方式获取，可以通过数据库，可以通过配置文件
	dirver := &model.Driver{}
	err := conf.Section("oss").MapTo(dirver)
	if err != nil {
		gowk.Panic(gowk.ERR, err.Error())
	}
	return oss.NewDriver(dirver)
}
