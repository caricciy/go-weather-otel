package util

import "regexp"

// CheckCEPIsValid validates Brazilian CEP format (8 digits)
func CheckCEPIsValid(cep string) bool {
	if cep == "" || len(cep) != 8 {
		return false
	}
	check, _ := regexp.MatchString(`^[0-9]{8}$`, cep)
	return check
}
