package bangs

import "github.com/go-playground/validator/v10"

// Generate new const library file with go generate
//
//go:generate echo "[INFO] Generating library file"
//go:generate go run tools/writeconsts/main.go

type Bang struct {
	Category    Category    `json:"c" validate:"omitempty,oneof=Entertainment Multimedia News 'Online Services' Research Shopping Tech Translation"`
	SubCategory SubCategory `json:"sc"`
	Name        string      `json:"s" validate:"required"`
	Bang        string      `json:"t" validate:"required"` // Trigger
	Domain      string      `json:"d"`
	URL         string      `json:"u" validate:"required"`
	R           int         `json:"r"` // some number, don't know what it means, maybe revision?  maybe redirect?  Larger number for more popular apps; 0 for most
}

// Validate Bang struct
// https://stackoverflow.com/a/71934231
func (b *Bang) Validate() error {
	validate := validator.New(validator.WithRequiredStructEnabled())
	return validate.Struct(b)
}
