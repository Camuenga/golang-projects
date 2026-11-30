package validators

import (
	"regexp"
)

func isEmailValid(email string) bool {

	var regexEmail = regexp.MustCompile(`^[a-zA-Z0-9.!#$%&'*+/=?^_\x60{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$`)

	if len(email) < 3 || len(email) > 254 || !regexEmail.MatchString(email) {
		return false
	}
	return true
}
