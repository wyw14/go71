package record

import "errors"

var ErrInvalid = errors.New("invalid retention value")

func Validate(e RetentionRecord) error {
	if e.ID == "" { return ErrInvalid }
	if e.Priority <= 0 { return ErrInvalid }
	return nil
}
