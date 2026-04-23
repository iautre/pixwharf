package dto

type AddAppParams struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Dir         string `json:"dir"`
	DriverId    uint64 `json:"driverId"`
}

type UpdateAppParams struct {
	DriverId    uint64 `json:"driverId"`
	Dir         string `json:"dir"`
	Description string `json:"description"`
}
