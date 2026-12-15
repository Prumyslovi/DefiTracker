package domain

func ValidUUID(value string) bool {
	if len(value) != 36 { return false }
	for i := 0; i < len(value); i++ {
		char := value[i]
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if char != '-' { return false }
			continue
		}
		if !(char >= '0' && char <= '9') && !(char >= 'a' && char <= 'f') && !(char >= 'A' && char <= 'F') { return false }
	}
	return true
}
