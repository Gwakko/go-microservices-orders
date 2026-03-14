package api

import (
	"fmt"
	"strings"
)

// Validate checks that a CreateOrderRequest is well-formed.
func (r *CreateOrderRequest) Validate() error {
	var errs []string

	if r.UserID == "" {
		errs = append(errs, "user_id is required")
	}

	if len(r.Items) == 0 {
		errs = append(errs, "items must not be empty")
	}

	for i, item := range r.Items {
		if item.ProductID == "" {
			errs = append(errs, fmt.Sprintf("items[%d].product_id is required", i))
		}
		if item.Name == "" {
			errs = append(errs, fmt.Sprintf("items[%d].name is required", i))
		}
		if item.Quantity <= 0 {
			errs = append(errs, fmt.Sprintf("items[%d].quantity must be greater than 0", i))
		}
		if item.PriceCents <= 0 {
			errs = append(errs, fmt.Sprintf("items[%d].price_cents must be greater than 0", i))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("validation: %s", strings.Join(errs, "; "))
	}
	return nil
}
