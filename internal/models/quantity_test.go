package models_test

import (
	"encoding/json"
	"errors"
	"math"
	"testing"

	"alatteknik/internal/models"
)

func TestParseQuantityValid(t *testing.T) {
	cases := []struct {
		input    string
		expected models.Quantity
	}{
		{"1", 1000},
		{"2.5", 2500},
		{"3.75", 3750},
		{"0.125", 125},
		{"12.250", 12250},
		{"0", 0},
		{"0.000", 0},
		{"  10.5  ", 10500},
	}

	for _, tc := range cases {
		got, err := models.ParseQuantity(tc.input)
		if err != nil {
			t.Fatalf("ParseQuantity(%q) gagal dengan error: %v", tc.input, err)
		}
		if got != tc.expected {
			t.Errorf("ParseQuantity(%q) = %d, diharapkan %d", tc.input, got, tc.expected)
		}
	}
}

func TestFormatQuantity(t *testing.T) {
	cases := []struct {
		input    models.Quantity
		expected string
	}{
		{1000, "1"},
		{2500, "2.5"},
		{3750, "3.75"},
		{125, "0.125"},
		{12250, "12.25"},
		{0, "0"},
		{10000, "10"},
		{8750, "8.75"},
	}

	for _, tc := range cases {
		got := models.FormatQuantity(tc.input)
		if got != tc.expected {
			t.Errorf("FormatQuantity(%d) = %q, diharapkan %q", tc.input, got, tc.expected)
		}
	}
}

func TestQuantityValidationAndInvalidInputs(t *testing.T) {
	// 1. Quantity nol ditolak untuk transaksi
	if err := models.ValidateQuantity(0); !errors.Is(err, models.ErrQuantityNonPositive) {
		t.Errorf("ValidateQuantity(0) seharusnya mengembalikan ErrQuantityNonPositive, aktual: %v", err)
	}

	// 2. Quantity negatif ditolak
	negQty, err := models.ParseQuantity("-2.5")
	if err != nil {
		t.Fatalf("ParseQuantity(-2.5) gagal: %v", err)
	}
	if err := models.ValidateQuantity(negQty); !errors.Is(err, models.ErrQuantityNegative) {
		t.Errorf("ValidateQuantity(-2500) seharusnya mengembalikan ErrQuantityNegative, aktual: %v", err)
	}
	if err := models.ValidateStockBalance(negQty); !errors.Is(err, models.ErrQuantityNegative) {
		t.Errorf("ValidateStockBalance(-2500) seharusnya mengembalikan ErrQuantityNegative, aktual: %v", err)
	}

	// 3. Lebih dari tiga angka desimal ditolak
	if _, err := models.ParseQuantity("1.2345"); !errors.Is(err, models.ErrQuantityPrecision) {
		t.Errorf("ParseQuantity(1.2345) seharusnya ditolak dengan ErrQuantityPrecision, aktual: %v", err)
	}

	// 4. Input nonnumerik ditolak
	invalidInputs := []string{"abc", "12,5", "1.2.3", "10m", ".5", "5.", "1e3", "--1"}
	for _, inp := range invalidInputs {
		if _, err := models.ParseQuantity(inp); err == nil {
			t.Errorf("ParseQuantity(%q) seharusnya gagal namun berhasil", inp)
		}
	}

	// 5. Input kosong ditolak
	if _, err := models.ParseQuantity(""); !errors.Is(err, models.ErrQuantityEmpty) {
		t.Errorf("ParseQuantity(\"\") seharusnya mengembalikan ErrQuantityEmpty, aktual: %v", err)
	}
	if _, err := models.ParseQuantity("   "); !errors.Is(err, models.ErrQuantityEmpty) {
		t.Errorf("ParseQuantity(\"   \") seharusnya mengembalikan ErrQuantityEmpty, aktual: %v", err)
	}

	// 6. Overflow ditolak
	if _, err := models.ParseQuantity("9223372036854776"); !errors.Is(err, models.ErrQuantityOverflow) {
		t.Errorf("ParseQuantity(9223372036854776) seharusnya mengembalikan ErrQuantityOverflow, aktual: %v", err)
	}
	if _, err := models.AddQuantity(models.Quantity(math.MaxInt64), 1); !errors.Is(err, models.ErrQuantityOverflow) {
		t.Errorf("AddQuantity pada batas MaxInt64 seharusnya mengembalikan ErrQuantityOverflow, aktual: %v", err)
	}
}

func TestQuantityJSONSerialization(t *testing.T) {
	type samplePayload struct {
		Quantity models.Quantity `json:"quantity"`
	}

	rawJSON := []byte(`{"quantity": 2.5}`)
	var decoded samplePayload
	if err := json.Unmarshal(rawJSON, &decoded); err != nil {
		t.Fatalf("Gagal unmarshal JSON: %v", err)
	}
	if decoded.Quantity != 2500 {
		t.Fatalf("Diharapkan Quantity internal 2500, aktual %d", decoded.Quantity)
	}

	encoded, err := json.Marshal(decoded)
	if err != nil {
		t.Fatalf("Gagal marshal JSON: %v", err)
	}
	if string(encoded) != `{"quantity":2.5}` {
		t.Fatalf("Hasil JSON marshal tidak sesuai: %s", string(encoded))
	}
}
