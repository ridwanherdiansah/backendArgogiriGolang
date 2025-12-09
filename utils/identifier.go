package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var secretKey = []byte("xamplesekreat")

// GENERATE IDENTIFIER
func GenerateIdentifier(UserID int) string {
	data := fmt.Sprintf("%d", UserID)

	// HMAC-SHA256
	h := hmac.New(sha256.New, secretKey)
	h.Write([]byte(data))

	sign := base64.StdEncoding.EncodeToString(h.Sum(nil))

	// format mirip token: 12345.VERYLONGSIGNATURE
	return fmt.Sprintf("%d.%s", UserID, sign)
}

// PARSED ID DAN SIGNATURE
func ParseIdentifier(identifier string) (int, string, error) {
	parts := strings.Split(identifier, ".")
	if len(parts) != 2 {
		return 0, "", errors.New("identifier tidak valid")
	}

	id, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", errors.New("id tidak valid")
	}

	return id, parts[1], nil
}

// VALIDATE SIGNATURE
func ValidateIdentifier(identifier string) (int, error) {
	id, _, err := ParseIdentifier(identifier)
	if err != nil {
		return 0, err
	}

	// generate ulang signature
	expected := GenerateIdentifier(id)

	// compare full identifier
	if identifier != expected {
		return 0, errors.New("identifier tidak sesuai")
	}

	return id, nil
}
