package constant

import (
	"github.com/iautre/gowk"
)

var (
	ERR_AUTH      = gowk.NewErrorCode(401, "认证失败")
	ERR_APP_KEY   = gowk.NewErrorCode(500, "应用校验错误")
	ERR_APP_TOKEN = gowk.NewErrorCode(500, "应用校验错误")
	ERR_NO_APP    = gowk.NewErrorCode(404, "应用不存在")
	ERR_NO_DRIVER = gowk.NewErrorCode(404, "存储驱动不存在")

	ERR_FILE_PROCESS = gowk.NewErrorCode(502, "图片处理失败")
)
