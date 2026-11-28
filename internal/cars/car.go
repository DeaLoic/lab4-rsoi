package cars

// Car is the API representation of a car.
type Car struct {
	CarUID             string `json:"carUid"`
	Brand              string `json:"brand"`
	Model              string `json:"model"`
	RegistrationNumber string `json:"registrationNumber"`
	Power              *int   `json:"power"`
	Type               *string `json:"type"`
	Price              int    `json:"price"`
	Available          bool   `json:"available"`
}

// Page is the paginated cars response.
type Page struct {
	Page          int    `json:"page"`
	PageSize      int    `json:"pageSize"`
	TotalElements int    `json:"totalElements"`
	Items         []Car  `json:"items"`
}
