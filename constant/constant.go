package constant

const (
	FILE_KEY                   = "name" //文件key
	IMAGE_PROCESS_TYPE         = "tp"   //图片处理压缩类型
	APP_KEY                    = "key"
	DEFAULT_IMAGE_PROCESS_TYPE = "0" //图片默认压缩类型
)

var PROCESS_TYPE = map[string]string{
	"0": DEFAULT_IMAGE_PROCESS_TYPE,
	"1": "fhd",
	// "2": "qhd",
	// "3": "uhd",
}
