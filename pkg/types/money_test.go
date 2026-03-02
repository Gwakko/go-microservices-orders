package types

import (
	"encoding/json"
	"testing"
)

func TestNewMoney(t *testing.T) {
	tests := []struct {
		name     string
		dollars  int64
		cents    int64
		wantCents int64
	}{
		{"twelve fifty", 12, 50, 1250},
		{"zero", 0, 0, 0},
		{"only cents", 0, 99, 99},
		{"only dollars", 5, 0, 500},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewMoney(tt.dollars, tt.cents)
			if m.Cents() != tt.wantCents {
				t.Fatalf("NewMoney(%d, %d).Cents() = %d, want %d", tt.dollars, tt.cents, m.Cents(), tt.wantCents)
			}
		})
	}
}

func TestMoney_Dollars(t *testing.T) {
	m := NewMoney(12, 50)
	if got := m.Dollars(); got != 12.50 {
		t.Fatalf("Dollars() = %f, want 12.50", got)
	}
}

func TestMoney_String(t *testing.T) {
	tests := []struct {
		money Money
		want  string
	}{
		{NewMoney(12, 50), "12.50"},
		{NewMoney(0, 5), "0.05"},
		{NewMoney(100, 0), "100.00"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.money.String(); got != tt.want {
				t.Fatalf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMoney_Add(t *testing.T) {
	a := NewMoney(10, 50)
	b := NewMoney(5, 25)
	got := a.Add(b)
	want := NewMoney(15, 75)
	if got != want {
		t.Fatalf("Add() = %v, want %v", got, want)
	}
}

func TestMoney_Sub(t *testing.T) {
	a := NewMoney(10, 50)
	b := NewMoney(5, 25)
	got := a.Sub(b)
	want := NewMoney(5, 25)
	if got != want {
		t.Fatalf("Sub() = %v, want %v", got, want)
	}
}

func TestMoney_Mul(t *testing.T) {
	m := NewMoney(5, 50)
	got := m.Mul(3)
	want := NewMoney(16, 50)
	if got != want {
		t.Fatalf("Mul() = %v, want %v", got, want)
	}
}

func TestMoney_JSONRoundTrip(t *testing.T) {
	original := NewMoney(12, 50)
	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Marshal error: %v", err)
	}

	// Should marshal as string "12.50"
	if string(data) != `"12.50"` {
		t.Fatalf("expected JSON %q, got %s", "12.50", string(data))
	}

	var restored Money
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	if restored != original {
		t.Fatalf("round-trip: got %v, want %v", restored, original)
	}
}

func TestMoney_JSONUnmarshalFromNumber(t *testing.T) {
	var m Money
	if err := json.Unmarshal([]byte(`12.50`), &m); err != nil {
		t.Fatalf("Unmarshal error: %v", err)
	}
	want := NewMoney(12, 50)
	if m != want {
		t.Fatalf("unmarshal from number: got %v, want %v", m, want)
	}
}
