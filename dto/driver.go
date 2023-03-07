package dto

type AddDriverParams struct {
	Provider string `json:"provider"`
	Bucket   string `json:"bucket"`
	Endpoint string `json:"endpoint"`
	Key      string `json:"key"`
	Secret   string `json:"secret"`
	Dir      string `json:"dir"`
	Style    string `json:"style"`
}
