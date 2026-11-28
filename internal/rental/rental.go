package rental

// Rental is the API representation of a rental (RentalResponse).
// CarUID and PaymentUID are internal: they are used for enrichment
// through the gateway and are not serialized.
type Rental struct {
	RentalUID string       `json:"rentalUid"`
	Status    string       `json:"status"`
	DateFrom  string       `json:"dateFrom"`
	DateTo    string       `json:"dateTo"`
	Car       *CarInfo     `json:"car"`
	Payment   *PaymentInfo `json:"payment"`

	CarUID     string `json:"-"`
	PaymentUID string `json:"-"`
}

// CarInfo is the car part of a rental response.
type CarInfo struct {
	CarUID             string `json:"carUid"`
	Brand              string `json:"brand"`
	Model              string `json:"model"`
	RegistrationNumber string `json:"registrationNumber"`
}

// PaymentInfo is the payment part of a rental response. omitempty keeps
// the degradation fallback serializable as an empty object {} — that is
// exactly what the failover tests expect when Payment Service is down.
type PaymentInfo struct {
	PaymentUID string `json:"paymentUid,omitempty"`
	Status     string `json:"status,omitempty"`
	Price      int    `json:"price,omitempty"`
}

// CreatedRental is the response to a rental creation (CreateRentalResponse).
type CreatedRental struct {
	RentalUID string       `json:"rentalUid"`
	Status    string       `json:"status"`
	CarUID    string       `json:"carUid"`
	DateFrom  string       `json:"dateFrom"`
	DateTo    string       `json:"dateTo"`
	Payment   *PaymentInfo `json:"payment"`
}
