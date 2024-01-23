package dto

type AddAppParams struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Dir         string `json:"dir"`
	DriverId    int64  `json:"driverId"`
}
