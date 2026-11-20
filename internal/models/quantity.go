package models

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// QuantityScale adalah faktor skala tetap (fixed-point) untuk penyimpanan kuantitas di SQLite.
// 1 unit utuh = 1000 (mendukung hingga 3 angka di belakang koma tanpa floating-point).
const QuantityScale int64 = 1000

const maxUnscaledQuantity int64 = math.MaxInt64 / QuantityScale

var (
	ErrQuantityEmpty        = errors.New("nilai kuantitas tidak boleh kosong")
	ErrQuantityInvalid      = errors.New("format kuantitas tidak valid")
	ErrQuantityPrecision    = errors.New("kuantitas maksimal memiliki 3 angka di belakang koma")
	ErrQuantityOverflow     = errors.New("nilai kuantitas melebihi batas maksimum int64")
	ErrQuantityNonPositive  = errors.New("kuantitas transaksi harus lebih besar dari nol")
	ErrQuantityNegative     = errors.New("kuantitas atau stok tidak boleh bernilai negatif")
	ErrQuantityInsufficient = errors.New("stok tidak mencukupi untuk dikurangi")
)

// Quantity merepresentasikan kuantitas barang dalam format fixed-point integer (skala 1.000).
// Contoh: 1 = 1000, 2.5 = 2500, 3.75 = 3750, 0.125 = 125.
type Quantity int64

// NewQuantityFromInt membuat Quantity dari nilai bilangan bulat utuh (misal 10 unit -> 10000).
func NewQuantityFromInt(wholeUnits int64) (Quantity, error) {
	if wholeUnits > maxUnscaledQuantity || wholeUnits < -maxUnscaledQuantity {
		return 0, ErrQuantityOverflow
	}
	return Quantity(wholeUnits * QuantityScale), nil
}

// ParseQuantity mengonversi string angka desimal (contoh: "1", "2.5", "3.75", "0.125", "12.250")
// menjadi Quantity (fixed-point skala 1000) tanpa menggunakan float64.
func ParseQuantity(raw string) (Quantity, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, ErrQuantityEmpty
	}

	negative := false
	if strings.HasPrefix(s, "+") {
		s = s[1:]
	} else if strings.HasPrefix(s, "-") {
		negative = true
		s = s[1:]
	}

	if s == "" {
		return 0, ErrQuantityInvalid
	}

	// Tolak notasi eksponensial atau karakter selain digit dan satu titik desimal
	parts := strings.Split(s, ".")
	if len(parts) > 2 {
		return 0, ErrQuantityInvalid
	}

	intPartStr := parts[0]
	fracPartStr := ""
	if len(parts) == 2 {
		fracPartStr = parts[1]
	}

	// Harus memiliki setidaknya satu digit pada bagian bulat dan (jika ada titik) bagian pecahan
	if intPartStr == "" || (len(parts) == 2 && fracPartStr == "") {
		return 0, ErrQuantityInvalid
	}

	if !isAllDigits(intPartStr) || !isAllDigits(fracPartStr) {
		return 0, ErrQuantityInvalid
	}

	if len(fracPartStr) > 3 {
		return 0, ErrQuantityPrecision
	}

	whole, err := strconv.ParseInt(intPartStr, 10, 64)
	if err != nil {
		if errors.Is(err, strconv.ErrRange) {
			return 0, ErrQuantityOverflow
		}
		return 0, ErrQuantityInvalid
	}

	if whole > maxUnscaledQuantity {
		return 0, ErrQuantityOverflow
	}

	scaledWhole := whole * QuantityScale

	var fracValue int64
	if fracPartStr != "" {
		// Pad kanan dengan '0' hingga tepat 3 digit (misal "5" -> "500", "75" -> "750", "125" -> "125")
		paddedFrac := fracPartStr + strings.Repeat("0", 3-len(fracPartStr))
		fracValue, err = strconv.ParseInt(paddedFrac, 10, 64)
		if err != nil {
			return 0, ErrQuantityInvalid
		}
	}

	if scaledWhole > math.MaxInt64-fracValue {
		return 0, ErrQuantityOverflow
	}

	total := scaledWhole + fracValue
	if negative {
		if total == 0 {
			return 0, nil
		}
		return Quantity(-total), nil
	}

	return Quantity(total), nil
}

// FormatQuantity mengubah nilai internal Quantity (skala 1000) menjadi string desimal bersih.
// Contoh: 1000 -> "1", 2500 -> "2.5", 3750 -> "3.75", 125 -> "0.125", 12250 -> "12.25".
func FormatQuantity(q Quantity) string {
	val := int64(q)
	if val == 0 {
		return "0"
	}

	sign := ""
	if val < 0 {
		sign = "-"
		if val == math.MinInt64 {
			// Pengaman ekstrem untuk batas bawah int64
			return "-9223372036854775.808"
		}
		val = -val
	}

	whole := val / QuantityScale
	frac := val % QuantityScale

	if frac == 0 {
		return sign + strconv.FormatInt(whole, 10)
	}

	fracStr := fmt.Sprintf("%03d", frac)
	fracStr = strings.TrimRight(fracStr, "0")
	return fmt.Sprintf("%s%d.%s", sign, whole, fracStr)
}

// String mengimplementasikan fmt.Stringer.
func (q Quantity) String() string {
	return FormatQuantity(q)
}

// Raw mengembalikan nilai integer internal berskala 1000.
func (q Quantity) Raw() int64 {
	return int64(q)
}

// IsWholeUnit memeriksa apakah kuantitas merupakan bilangan bulat utuh (tanpa pecahan desimal).
// Berguna untuk validasi produk bernomor seri (is_serialized = 1).
func (q Quantity) IsWholeUnit() bool {
	return int64(q)%QuantityScale == 0
}

// AddQuantity menjumlahkan dua Quantity dengan pemeriksaan overflow int64.
func AddQuantity(a, b Quantity) (Quantity, error) {
	av := int64(a)
	bv := int64(b)
	if (bv > 0 && av > math.MaxInt64-bv) || (bv < 0 && av < math.MinInt64-bv) {
		return 0, ErrQuantityOverflow
	}
	return Quantity(av + bv), nil
}

// SubtractQuantity mengurangkan b dari a (a - b) dan memastikan hasil tidak negatif atau overflow.
func SubtractQuantity(a, b Quantity) (Quantity, error) {
	if b < 0 {
		return 0, ErrQuantityNegative
	}
	if a < b {
		return 0, ErrQuantityInsufficient
	}
	return Quantity(int64(a) - int64(b)), nil
}

// ValidateQuantity memastikan kuantitas transaksi valid (harus > 0).
func ValidateQuantity(q Quantity) error {
	if q < 0 {
		return ErrQuantityNegative
	}
	if q == 0 {
		return ErrQuantityNonPositive
	}
	return nil
}

// ValidateStockBalance memastikan saldo stok tidak negatif (>= 0).
func ValidateStockBalance(q Quantity) error {
	if q < 0 {
		return ErrQuantityNegative
	}
	return nil
}

// MarshalJSON mengubah Quantity menjadi angka desimal JSON (misal 2500 -> 2.5) tanpa float64.
func (q Quantity) MarshalJSON() ([]byte, error) {
	return []byte(FormatQuantity(q)), nil
}

// UnmarshalJSON membaca angka JSON (baik angka 2.5 maupun string "2.5") menggunakan
// parser desimal berbasis string tanpa konversi float64.
func (q *Quantity) UnmarshalJSON(data []byte) error {
	raw := strings.TrimSpace(string(data))
	if raw == "" || raw == "null" {
		return ErrQuantityEmpty
	}

	// Jika dikirim sebagai JSON string (misal "2.5"), kupas tanda kutipnya
	if len(raw) >= 2 && strings.HasPrefix(raw, `"`) && strings.HasSuffix(raw, `"`) {
		raw = raw[1 : len(raw)-1]
	}

	parsed, err := ParseQuantity(raw)
	if err != nil {
		return err
	}
	*q = parsed
	return nil
}

// Value mengimplementasikan driver.Valuer untuk menyimpan int64 berskala 1000 ke SQLite INTEGER.
func (q Quantity) Value() (driver.Value, error) {
	return int64(q), nil
}

// Scan mengimplementasikan sql.Scanner untuk membaca kolom INTEGER dari SQLite.
func (q *Quantity) Scan(src any) error {
	if src == nil {
		*q = 0
		return nil
	}
	switch v := src.(type) {
	case int64:
		*q = Quantity(v)
		return nil
	case int:
		*q = Quantity(int64(v))
		return nil
	case string:
		parsed, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return fmt.Errorf("gagal memindai string ke Quantity: %w", err)
		}
		*q = Quantity(parsed)
		return nil
	case []byte:
		parsed, err := strconv.ParseInt(string(v), 10, 64)
		if err != nil {
			return fmt.Errorf("gagal memindai bytes ke Quantity: %w", err)
		}
		*q = Quantity(parsed)
		return nil
	default:
		return fmt.Errorf("tipe sumber SQL tidak didukung untuk Quantity: %T", src)
	}
}

func isAllDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
