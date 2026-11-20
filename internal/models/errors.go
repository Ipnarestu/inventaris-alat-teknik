package models

import "errors"

var (
	ErrNotFound      = errors.New("data tidak ditemukan")
	ErrDuplicate     = errors.New("data dengan kode atau nama tersebut sudah terdaftar")
	ErrValidation    = errors.New("data input tidak valid")
	ErrForeignKey    = errors.New("referensi relasi data tidak valid")
	ErrInUse         = errors.New("data tidak dapat dihapus karena sedang digunakan")
	ErrStockReadOnly = errors.New("current_stock bersifat read-only pada modul katalog dan hanya dapat diubah melalui transaksi mutasi stok")
)

// DomainError membungkus jenis error domain dengan pesan yang ramah pengguna.
type DomainError struct {
	Kind    error
	Message string
}

func (e *DomainError) Error() string {
	return e.Message
}

func (e *DomainError) Unwrap() error {
	return e.Kind
}

func NewValidationError(msg string) error {
	return &DomainError{Kind: ErrValidation, Message: msg}
}

func NewDuplicateError(msg string) error {
	return &DomainError{Kind: ErrDuplicate, Message: msg}
}

func NewNotFoundError(msg string) error {
	return &DomainError{Kind: ErrNotFound, Message: msg}
}

func NewForeignKeyError(msg string) error {
	return &DomainError{Kind: ErrForeignKey, Message: msg}
}

func NewInUseError(msg string) error {
	return &DomainError{Kind: ErrInUse, Message: msg}
}
