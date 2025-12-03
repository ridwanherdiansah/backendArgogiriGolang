package service

import (
	"database/sql"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

var DB *sql.DB

// set db dari main
func SetDB(db *sql.DB) {
	DB = db
}

// REGISTRASI
func Registrasi(name, email, password string) (int64, error) {

	// check email
	exists, err := IsEmailExists(email)
	if err != nil {
		return 0, err
	}

	if exists {
		return 0, fmt.Errorf("EMAIL_EXISTS")
	}

	// hashed password
	hashedPassword, err := HashedPassword(password)
	if err != nil {
		return 0, fmt.Errorf("gagal hash password: %v", err)
	}

	// insert data
	query := "INSERT INTO users (name, email, password) VALUES (?, ?, ?)"

	result, err := DB.Exec(query, name, email, hashedPassword)
	if err != nil {
		return 0, fmt.Errorf("gagal insert data: %v", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("gagal mendapatakan ID:%v", err)
	}

	return id, nil
}

// CHECK EMAIL
func IsEmailExists(email string) (bool, error) {
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM users WHERE email = ?)"

	err := DB.QueryRow(query, email).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("gagal check email: %v", err)
	}

	return exists, nil
}

// HASH PASSWORD
func HashedPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(hashedPassword), nil

}
