package model

type Driver struct {
	Endpoint string `ini:"endpoint"`
	Key      string `ini:"key"`
	Secret   string `ini:"secret"`
	Bucket   string `ini:"bucket"`
}
