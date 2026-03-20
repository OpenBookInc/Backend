package validate

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/go-playground/validator/v10"
)

// v is the shared validator instance. Reusing it caches struct metadata for performance.
var v = validator.New()

// DecodeAndValidate decodes the JSON request body into dst and validates struct tags.
// Returns a descriptive error suitable for returning to the caller.
func DecodeAndValidate(r *http.Request, dst any) error {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}
	return Struct(dst)
}

// Struct validates a struct using its `validate` tags.
func Struct(s any) error {
	err := v.Struct(s)
	if err == nil {
		return nil
	}

	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		// Return the first validation failure with a readable message.
		f := ve[0]
		return fmt.Errorf("field %q failed validation: %s", f.Field(), f.Tag())
	}
	return err
}
