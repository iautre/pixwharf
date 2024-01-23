package constant

import (
	"github.com/iautre/imgcloud/internal/pkg/types"
)

const (
	DISABLE types.Status = iota //停用
	ENABLE                      //启用
)
const (
	DRIVER_PROVIDER_OSS = "oss"
)

const CONTEXT_APP_KEY = "CONTEXT_APP_KEY"
const CONTEXT_USER_KEY = "CONTEXT_USER_KEY"
const CONTEXT_DRIVER_KEY = "CONTEXT_DRIVER_KEY"

// 用户默认应用名，每个用户只有一个
const DEFAULT_APP_NAME string = "default"

const (
	USER_GROUP_ADMIN   = "ADMIN"
	USER_GROUP_DEFAULT = "DEFAULT"
)

const (
	FILE_KEY                   = "name"  //文件key
	IMAGE_PROCESS_TYPE         = "tp"    //图片处理压缩类型
	IMAGE_PROCESS_TYPE_OTHER   = "other" //图片处理压缩类型其他信息
	IMAGE_PROCESS_TYPE_SEP     = "!"     //图片压缩类型分割符
	APP_KEY                    = "key"
	DEFAULT_IMAGE_PROCESS_TYPE = "0" //图片默认压缩类型
)

//	var PROCESS_TYPE = func(tp string) (ok bool, name string, mime string, ext string) {
//		switch tp {
//		case "0":
//			ok = true
//		case "1":
//			ok, name, mime, ext = true, "webp", "image/webp", ".webp"
//		default:
//			ok = false
//		}
//		return
//	}
//
//	var PROCESS_TYPE = map[string]*model.ProcessType{
//		"0": nil,
//		"1": &model.ProcessType{Type: "1", Name: "webp", Mime: "image/webp", Ext: ".webp"},
//	}
var PROCESS_TYPE = map[string]string{"0": "", "1": ""}

const (
	PROCESS_STATUS_START   string = "start"
	PROCESS_STATUS_RESTART string = "restart"
	PROCESS_STATUS_FAIL    string = "fail"
	PROCESS_STATUS_OK      string = "success"
)
