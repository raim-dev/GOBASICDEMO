package endereco

import (
	"slices"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

func AddressType(address string) string {
	addressTypes := []string{"street", "avenue", "road"}
	convertToLowerCase := strings.ToLower(address)
	addressFirstWorld := strings.Split(convertToLowerCase, " ")[0]

	if slices.Contains(addressTypes, addressFirstWorld) {
		return cases.Title(language.Und).String(addressFirstWorld)
	}

	return "Type not found"
}
