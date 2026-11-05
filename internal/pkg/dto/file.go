package dto

type SaveFileParams struct {
	Path    string `json:"path"`
	Name    string `json:"name"`
	Size    int64  `json:"size"`
	Mime    string `json:"mime"`
	BizName string `json:"bizName"`
	BizKey  string `json:"bizKey"`
	// EXIF 元数据（前端解析后传入）
	Make         string  `json:"make"`
	Model        string  `json:"model"`
	LensModel    string  `json:"lensModel"`
	Software     string  `json:"software"`
	FNumber      string  `json:"fNumber"`
	ExposureTime string  `json:"exposureTime"`
	ISO          int     `json:"iso"`
	FocalLength  string  `json:"focalLength"`
	DateTaken    string  `json:"dateTaken"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	Altitude     float64 `json:"altitude"`
	ImgWidth     int     `json:"imgWidth"`
	ImgHeight    int     `json:"imgHeight"`
}

type STS struct {
	Provider        string `json:"provider" bson:"provider"`
	Dir             string `json:"dir" bson:"dir"`
	AccessKeyId     string `json:"accessKeyId"`
	AccessKeySecret string `json:"accessKeySecret"`

	StsToken     string `json:"stsToken"`
	TmpSecretId  string `json:"tmpSecretId,omitempty"`
	TmpSecretKey string `json:"tmpSecretKey,omitempty"`
	SessionToken string `json:"sessionToken,omitempty"`
	StartTime    int64  `json:"startTime,omitempty"`
	ExpiredTime  int64  `json:"expiredTime,omitempty"`
	Bucket       string `json:"bucket"`
	Region       string `json:"region"`
	Endpoint     string `json:"endpoint"`
}

// FileListQuery 文件列表查询参数（GET /api/file）
type FileListQuery struct {
	Page int
	Size int
	Q    string
	Tag  string
}

type ProcessParams struct {
	All  bool     `json:"all"`
	Ids  []uint64 `json:"ids"`
	Keys []string `json:"keys"`
}

// MigrateParams 在两个 driver 之间迁移文件
type MigrateParams struct {
	SourceDriverId uint64 `json:"sourceDriverId"`
	TargetDriverId uint64 `json:"targetDriverId"`
	// 迁移完成后是否删除源存储的对象（默认 false，保留源文件）
	DeleteSource bool `json:"deleteSource"`
}

// MigrationFailure 单个文件迁移失败的详情
type MigrationFailure struct {
	FileId uint64 `json:"fileId"`
	Key    string `json:"key"`
	Path   string `json:"path"`
	Error  string `json:"error"`
}

// MigrationResult 迁移结果统计
type MigrationResult struct {
	Total    int                 `json:"total"`
	Migrated int                 `json:"migrated"`
	Skipped  int                 `json:"skipped"`
	Failed   int                 `json:"failed"`
	Failures []*MigrationFailure `json:"failures,omitempty"`
}
