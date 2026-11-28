package payment

// Schema contains idempotent SQL applied on service startup.
var Schema = []string{
	`CREATE TABLE IF NOT EXISTS payment (
		id          SERIAL PRIMARY KEY,
		payment_uid uuid        NOT NULL,
		status      VARCHAR(20) NOT NULL
			CHECK (status IN ('PAID', 'CANCELED')),
		price       INT         NOT NULL
	)`,
}
