package validator

import (
	"fmt"
	"strings"
)

func EmailValidate(email string) error {

	// Пока условно
	if !strings.Contains(email, "@") {
		return fmt.Errorf("Invalid `email` format, it must be 'example@example.com'")
	}
	return nil
}

func PasswordValidate(password string) error {
	if len([]rune(password)) < 8 {
		return fmt.Errorf("'password' is too short, it must be greater than or equal 8 characters")
	}

	return nil
}
