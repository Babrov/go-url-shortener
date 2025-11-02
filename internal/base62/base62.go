package base62

const (
	base         uint64 = 62
	characterSet        = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
)

func Encode(input uint64) string {
	if input == 0 {
		return "0"
	}

	encoded := ""

	for input > 0 {
		mod := input % base
		input /= base
		encoded = string(characterSet[mod]) + encoded
	}

	return encoded
}
