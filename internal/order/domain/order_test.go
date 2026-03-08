package domain

import (
	"testing"

	"github.com/gwakko/go-microservices-orders/pkg/types"
)

func makeOrder(status OrderStatus) *Order {
	return &Order{
		ID:     "ord_test",
		UserID: "usr_test",
		Status: status,
		Items: []OrderItem{
			{ProductID: "p1", Name: "Widget", Quantity: 1, Price: types.NewMoney(10, 0)},
		},
	}
}

var allStatuses = []OrderStatus{
	StatusPending, StatusConfirmed, StatusProcessing, StatusPaid, StatusCancelled, StatusFailed,
}

func TestOrderConfirm(t *testing.T) {
	tests := []struct {
		from    OrderStatus
		wantErr bool
	}{
		{StatusPending, false},
		{StatusConfirmed, true},
		{StatusProcessing, true},
		{StatusPaid, true},
		{StatusCancelled, true},
		{StatusFailed, true},
	}
	for _, tt := range tests {
		t.Run(string(tt.from), func(t *testing.T) {
			o := makeOrder(tt.from)
			err := o.Confirm()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Confirm() from %s: err=%v, wantErr=%v", tt.from, err, tt.wantErr)
			}
			if err == nil && o.Status != StatusConfirmed {
				t.Fatalf("expected status confirmed, got %s", o.Status)
			}
		})
	}
}

func TestOrderStartProcessing(t *testing.T) {
	tests := []struct {
		from    OrderStatus
		wantErr bool
	}{
		{StatusPending, true},
		{StatusConfirmed, false},
		{StatusProcessing, true},
		{StatusPaid, true},
		{StatusCancelled, true},
		{StatusFailed, true},
	}
	for _, tt := range tests {
		t.Run(string(tt.from), func(t *testing.T) {
			o := makeOrder(tt.from)
			err := o.StartProcessing()
			if (err != nil) != tt.wantErr {
				t.Fatalf("StartProcessing() from %s: err=%v, wantErr=%v", tt.from, err, tt.wantErr)
			}
			if err == nil && o.Status != StatusProcessing {
				t.Fatalf("expected status processing, got %s", o.Status)
			}
		})
	}
}

func TestOrderMarkPaid(t *testing.T) {
	tests := []struct {
		from    OrderStatus
		wantErr bool
	}{
		{StatusPending, true},
		{StatusConfirmed, true},
		{StatusProcessing, false},
		{StatusPaid, true},
		{StatusCancelled, true},
		{StatusFailed, true},
	}
	for _, tt := range tests {
		t.Run(string(tt.from), func(t *testing.T) {
			o := makeOrder(tt.from)
			err := o.MarkPaid()
			if (err != nil) != tt.wantErr {
				t.Fatalf("MarkPaid() from %s: err=%v, wantErr=%v", tt.from, err, tt.wantErr)
			}
			if err == nil && o.Status != StatusPaid {
				t.Fatalf("expected status paid, got %s", o.Status)
			}
		})
	}
}

func TestOrderMarkFailed(t *testing.T) {
	tests := []struct {
		from    OrderStatus
		wantErr bool
	}{
		{StatusPending, true},
		{StatusConfirmed, true},
		{StatusProcessing, false},
		{StatusPaid, true},
		{StatusCancelled, true},
		{StatusFailed, true},
	}
	for _, tt := range tests {
		t.Run(string(tt.from), func(t *testing.T) {
			o := makeOrder(tt.from)
			err := o.MarkFailed()
			if (err != nil) != tt.wantErr {
				t.Fatalf("MarkFailed() from %s: err=%v, wantErr=%v", tt.from, err, tt.wantErr)
			}
			if err == nil && o.Status != StatusFailed {
				t.Fatalf("expected status failed, got %s", o.Status)
			}
		})
	}
}

func TestOrderCancel(t *testing.T) {
	tests := []struct {
		from    OrderStatus
		wantErr bool
	}{
		{StatusPending, false},
		{StatusConfirmed, false},
		{StatusProcessing, true},
		{StatusPaid, true},
		{StatusCancelled, true},
		{StatusFailed, true},
	}
	for _, tt := range tests {
		t.Run(string(tt.from), func(t *testing.T) {
			o := makeOrder(tt.from)
			err := o.Cancel()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Cancel() from %s: err=%v, wantErr=%v", tt.from, err, tt.wantErr)
			}
			if err == nil && o.Status != StatusCancelled {
				t.Fatalf("expected status cancelled, got %s", o.Status)
			}
		})
	}
}

func TestCalculateTotal(t *testing.T) {
	tests := []struct {
		name  string
		items []OrderItem
		want  types.Money
	}{
		{
			name: "single item",
			items: []OrderItem{
				{ProductID: "p1", Name: "A", Quantity: 2, Price: types.NewMoney(10, 50)},
			},
			want: types.NewMoney(21, 0),
		},
		{
			name: "multiple items",
			items: []OrderItem{
				{ProductID: "p1", Name: "A", Quantity: 1, Price: types.NewMoney(5, 0)},
				{ProductID: "p2", Name: "B", Quantity: 3, Price: types.NewMoney(2, 50)},
			},
			want: types.NewMoney(12, 50),
		},
		{
			name:  "empty items",
			items: []OrderItem{},
			want:  types.Money(0),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := &Order{Items: tt.items}
			o.CalculateTotal()
			if o.Total != tt.want {
				t.Fatalf("CalculateTotal() = %v, want %v", o.Total, tt.want)
			}
		})
	}
}
