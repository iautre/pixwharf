package constant

import "github.com/iautre/imgcloud/internal/pkg/types"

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

var PROCESS_TYPE = map[string]string{
	"0": DEFAULT_IMAGE_PROCESS_TYPE,
	"1": "image/webp",
	// "2": "qhd",
	// "3": "uhd",
}
var PROCESS_TYPE_STYLE = map[string]string{
	"1": "image/format,webp",
	// "2": "qhd",
	// "3": "uhd",
}

const (
	PROCESS_STATUS_START   string = "start"
	PROCESS_STATUS_RESTART string = "restart"
	PROCESS_STATUS_FAIL    string = "fail"
	PROCESS_STATUS_OK      string = "success"
)
