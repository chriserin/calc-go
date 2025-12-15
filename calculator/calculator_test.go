package calculator

import (
	"testing"
)

func TestAdd(t *testing.T) {
	tests := []struct {
		name string
		a, b int64
		want int64
	}{
		{"positive numbers", 5, 3, 8},
		{"negative numbers", -5, -3, -8},
		{"mixed signs", 5, -3, 2},
		{"zero", 0, 5, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Add(NewInteger(tt.a), NewInteger(tt.b))
			if err != nil {
				t.Errorf("Add(%v, %v) unexpected error: %v", tt.a, tt.b, err)
			}
			if !got.IsInteger() || got.AsInt() != tt.want {
				t.Errorf("Add(%v, %v) = %v, want %v", tt.a, tt.b, got.AsInt(), tt.want)
			}
		})
	}
}

func TestSubtract(t *testing.T) {
	tests := []struct {
		name string
		a, b int64
		want int64
	}{
		{"positive numbers", 10, 3, 7},
		{"negative result", 5, 8, -3},
		{"zero", 5, 5, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Subtract(NewInteger(tt.a), NewInteger(tt.b))
			if err != nil {
				t.Errorf("Subtract(%v, %v) unexpected error: %v", tt.a, tt.b, err)
			}
			if !got.IsInteger() || got.AsInt() != tt.want {
				t.Errorf("Subtract(%v, %v) = %v, want %v", tt.a, tt.b, got.AsInt(), tt.want)
			}
		})
	}
}

func TestMultiply(t *testing.T) {
	tests := []struct {
		name string
		a, b int64
		want int64
	}{
		{"positive numbers", 4, 5, 20},
		{"negative number", 5, -3, -15},
		{"zero", 5, 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Multiply(NewInteger(tt.a), NewInteger(tt.b))
			if err != nil {
				t.Errorf("Multiply(%v, %v) unexpected error: %v", tt.a, tt.b, err)
			}
			if !got.IsInteger() || got.AsInt() != tt.want {
				t.Errorf("Multiply(%v, %v) = %v, want %v", tt.a, tt.b, got.AsInt(), tt.want)
			}
		})
	}
}

func TestDivide(t *testing.T) {
	tests := []struct {
		name    string
		a, b    float64
		want    float64
		wantErr bool
	}{
		{"positive numbers", 10, 4, 2.5, false},
		{"negative number", 10, -2, -5, false},
		{"division by zero", 5, 0, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Divide(NewFloat(tt.a), NewFloat(tt.b))
			if (err != nil) != tt.wantErr {
				t.Errorf("Divide(%v, %v) error = %v, wantErr %v", tt.a, tt.b, err, tt.wantErr)
				return
			}
			if !tt.wantErr && got.AsFloat() != tt.want {
				t.Errorf("Divide(%v, %v) = %v, want %v", tt.a, tt.b, got.AsFloat(), tt.want)
			}
		})
	}
}

func TestIntegerDivide(t *testing.T) {
	tests := []struct {
		name    string
		a, b    int64
		want    int64
		wantErr bool
	}{
		{"positive numbers", 10, 3, 3, false},
		{"exact division", 10, 2, 5, false},
		{"division by zero", 5, 0, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := IntegerDivide(NewInteger(tt.a), NewInteger(tt.b))
			if (err != nil) != tt.wantErr {
				t.Errorf("IntegerDivide(%v, %v) error = %v, wantErr %v", tt.a, tt.b, err, tt.wantErr)
				return
			}
			if !tt.wantErr && got.AsInt() != tt.want {
				t.Errorf("IntegerDivide(%v, %v) = %v, want %v", tt.a, tt.b, got.AsInt(), tt.want)
			}
		})
	}
}
