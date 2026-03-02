package types

import "errors"

type OrderID string
type PaymentID string
type UserID string

func (id OrderID) String() string   { return string(id) }
func (id PaymentID) String() string { return string(id) }
func (id UserID) String() string    { return string(id) }

func (id OrderID) Validate() error {
	if id == "" {
		return errors.New("order ID is empty")
	}
	return nil
}

func (id PaymentID) Validate() error {
	if id == "" {
		return errors.New("payment ID is empty")
	}
	return nil
}

func (id UserID) Validate() error {
	if id == "" {
		return errors.New("user ID is empty")
	}
	return nil
}
