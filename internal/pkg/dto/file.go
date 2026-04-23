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

	StsToken string `json:"stsToken"`
	Bucket   string `json:"bucket"`
	Region   string `json:"region"`
	Endpoint string `json:"endpoint"`
}

type ProcessParams struct {
	All  bool     `json:"all"`
	Ids  []uint64 `json:"ids"`
	Keys []string `json:"keys"`
}
