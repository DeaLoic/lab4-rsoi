// Package gateway orchestrates the booking flow and proxies requests
// to the downstream services.
package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// Downstream call settings: transport errors are retried so that a
// service restart (scale to 0 and back) is survived without failing
// the user request.
const (
	downstreamAttempts = 5
	downstreamRetry    = time.Second
)

// Orchestrator talks to the downstream services.
type Orchestrator struct {
	http       *http.Client
	carsURL    string
	rentalURL  string
	paymentURL string
}

func New(carsURL, rentalURL, paymentURL string) *Orchestrator {
	return &Orchestrator{
		http:       &http.Client{Timeout: 5 * time.Second},
		carsURL:    carsURL,
		rentalURL:  rentalURL,
		paymentURL: paymentURL,
	}
}

// carInfo is the part of the car response the gateway needs.
type carInfo struct {
	CarUID    string `json:"carUid"`
	Price     int    `json:"price"`
	Available bool   `json:"available"`
}

// paymentInfo is the part of the payment response the gateway needs.
type paymentInfo struct {
	PaymentUID string `json:"paymentUid"`
	Status     string `json:"status"`
	Price      int    `json:"price"`
}

// rentalView is the part of the rental response the gateway needs
// for finish/cancel flows.
type rentalView struct {
	RentalUID string `json:"rentalUid"`
	Car       struct {
		CarUID string `json:"carUid"`
	} `json:"car"`
	Payment struct {
		PaymentUID string `json:"paymentUid"`
	} `json:"payment"`
}

// createRentalRequest is the internal rental creation contract.
type createRentalRequest struct {
	Username   string `json:"username"`
	CarUID     string `json:"carUid"`
	PaymentUID string `json:"paymentUid"`
	DateFrom   string `json:"dateFrom"`
	DateTo     string `json:"dateTo"`
}

// send performs an HTTP request to a downstream service. Transport
// errors (the service has no running pods) are retried several times.
func (o *Orchestrator) send(ctx context.Context, method, url, username string, payload []byte) (int, []byte, error) {
	var lastErr error
	for attempt := 1; attempt <= downstreamAttempts; attempt++ {
		if attempt > 1 {
			select {
			case <-time.After(downstreamRetry):
			case <-ctx.Done():
				return 0, nil, ctx.Err()
			}
		}

		req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(payload))
		if err != nil {
			return 0, nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		if username != "" {
			req.Header.Set("X-User-Name", username)
		}

		resp, err := o.http.Do(req)
		if err != nil {
			lastErr = err // service is down or not ready yet
			continue
		}
		raw, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}
		return resp.StatusCode, raw, nil
	}
	return 0, nil, lastErr
}

// do performs a JSON request; decodes a 2xx response into dst.
func (o *Orchestrator) do(ctx context.Context, method, url, username string, body, dst any) (int, error) {
	var payload []byte
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return 0, err
		}
		payload = b
	}

	status, raw, err := o.send(ctx, method, url, username, payload)
	if err != nil {
		return status, err
	}
	if dst != nil && status/100 == 2 {
		if err := json.Unmarshal(raw, dst); err != nil {
			return status, err
		}
	}
	return status, nil
}

// doRaw is like do but returns the 2xx body as-is.
func (o *Orchestrator) doRaw(ctx context.Context, method, url, username string, body any) (int, []byte, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return 0, nil, err
	}
	return o.send(ctx, method, url, username, payload)
}

func (o *Orchestrator) car(ctx context.Context, uid string) (*carInfo, int, error) {
	if uuid.Validate(uid) != nil {
		return nil, http.StatusNotFound, nil
	}
	var c carInfo
	status, err := o.do(ctx, http.MethodGet, fmt.Sprintf("%s/api/v1/cars/%s", o.carsURL, uid), "", nil, &c)
	if err != nil || status != http.StatusOK {
		return nil, status, err
	}
	return &c, status, nil
}

func (o *Orchestrator) setCarAvailability(ctx context.Context, uid string, available bool) (int, error) {
	action := "unreserve"
	if !available {
		action = "reserve"
	}
	return o.do(ctx, http.MethodPost,
		fmt.Sprintf("%s/api/v1/cars/%s/%s", o.carsURL, uid, action), "", nil, nil)
}

func (o *Orchestrator) createPayment(ctx context.Context, price int) (*paymentInfo, int, error) {
	var p paymentInfo
	status, err := o.do(ctx, http.MethodPost,
		fmt.Sprintf("%s/api/v1/payment", o.paymentURL), "", map[string]int{"price": price}, &p)
	if err != nil || status != http.StatusOK {
		return nil, status, err
	}
	return &p, status, nil
}

func (o *Orchestrator) cancelPayment(ctx context.Context, uid string) error {
	_, err := o.do(ctx, http.MethodDelete,
		fmt.Sprintf("%s/api/v1/payment/%s", o.paymentURL, uid), "", nil, nil)
	return err
}

func (o *Orchestrator) rental(ctx context.Context, uid, username string) (*rentalView, int, error) {
	var rv rentalView
	status, err := o.do(ctx, http.MethodGet,
		fmt.Sprintf("%s/api/v1/rental/%s", o.rentalURL, uid), username, nil, &rv)
	if err != nil || status != http.StatusOK {
		return nil, status, err
	}
	return &rv, status, nil
}

func (o *Orchestrator) finishRental(ctx context.Context, uid, username string) (int, error) {
	return o.do(ctx, http.MethodPost,
		fmt.Sprintf("%s/api/v1/rental/%s/finish", o.rentalURL, uid), username, nil, nil)
}

func (o *Orchestrator) cancelRental(ctx context.Context, uid, username string) (int, error) {
	return o.do(ctx, http.MethodDelete,
		fmt.Sprintf("%s/api/v1/rental/%s", o.rentalURL, uid), username, nil, nil)
}

func (o *Orchestrator) createRental(ctx context.Context, username string, req createRentalRequest) (int, []byte, error) {
	return o.doRaw(ctx, http.MethodPost,
		fmt.Sprintf("%s/api/v1/rental", o.rentalURL), username, req)
}

// rentalDays returns the number of full days between the rental dates.
func rentalDays(from, to time.Time) int {
	return int(to.Sub(from).Hours() / 24)
}
