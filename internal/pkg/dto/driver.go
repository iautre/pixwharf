package dto

type AddDriverParams struct {
	Provider    string `json:"provider"`
	Bucket      string `json:"bucket"`
	Region      string `json:"region"`
	Endpoint    string `json:"endpoint"`
	StsEndpoint string `json:"stsEndpoint"`
	Key         string `json:"key"`
	Secret      string `json:"secret"`
	Dir         string `json:"dir"`
	Style       string `json:"style"`
	Domain      string `json:"domain"`
	Cdn         string `json:"cdn"`

	DurationSeconds *int64  `json:"durationSeconds,omitempty"`
	RoleArn         *string `json:"roleArn,omitempty"`
	RoleSessionName *string `json:"roleSessionName,omitempty"`
}
