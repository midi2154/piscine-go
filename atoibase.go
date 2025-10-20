package piscine

func AtoiBase(s string, base string) int {
    // Validate the base first
    if !isValidBase(base) {
        return 0
    }

    baseLen := len(base)
    result := 0

    // Convert each character to its numerical value
    for i := 0; i < len(s); i++ {
        char := s[i]
        digitValue := -1
        
        // Find the position of the character in the base
        for j := 0; j < baseLen; j++ {
            if base[j] == char {
                digitValue = j
                break
            }
        }
        
        // If character not found in base, return 0
        if digitValue == -1 {
            return 0
        }
        
        // Calculate: result = result * baseLen + digitValue
        result = result*baseLen + digitValue
    }

    return result
}

func isValidBase(base string) bool {
    // Base must contain at least 2 characters
    if len(base) < 2 {
        return false
    }

    // Check for + or - characters and uniqueness
    seen := make(map[byte]bool)
    for i := 0; i < len(base); i++ {
        char := base[i]
        if char == '+' || char == '-' {
            return false
        }
        if seen[char] {
            return false
        }
        seen[char] = true
    }
    return true
} remove comment