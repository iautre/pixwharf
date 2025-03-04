package dto

type SaveFileParams struct {
	Path    string `json:"path"`
	Name    string `json:"name"`
	Size    int64  `json:"size" bson:"size"`
	Mime    string `json:"mime" bson:"mime"`
	BizName string `json:"bizName"`
	BizKey  string `json:"bizKey"`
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
