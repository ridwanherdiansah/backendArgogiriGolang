package service

import (
	"errors"
	"fmt"
	"golang/utils"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailExists   = errors.New("EMAIL_EXISTS")
	ErrEmailNotFound = errors.New("EMAIL_NOT_FOUND")
	ErrWrongPassword = errors.New("WRONG_PASSWORD")
	ErrDBQuery       = errors.New("DB_QUERY_ERROR")
)

// REGISTRASI
func Registrasi(name, email, password string) error {

	// 1. check email
	exists, err := IsEmailExists(email)
	if err != nil {
		return err
	}

	if exists {
		return ErrEmailExists
	}

	// 2. hashed password
	hashedPassword, err := utils.HashedPassword(password)
	if err != nil {
		return fmt.Errorf("gagal hash password: %v", ErrDBQuery)
	}

	// 3. insert data
	query := "INSERT INTO users (name, email, password) VALUES (?, ?, ?)"

	_, err = DB.Exec(query, name, email, hashedPassword)
	if err != nil {
		return fmt.Errorf("gagal insert data: %v", ErrDBQuery)
	}

	// 4. Jika lolos semua
	return nil
}

// LOGIN
func Login(email, password string) (string, error) {

	// 1. Cek apakah email terdaftar
	exists, err := IsEmailExists(email)
	if err != nil {
		return "", err
	}

	if !exists {
		return "", ErrEmailNotFound
	}

	// 2. Ambil hashed password saja
	var id int
	var hashedPassword string

	query := "SELECT id, password FROM users WHERE email = ? LIMIT 1"
	err = DB.QueryRow(query, email).Scan(&id, &hashedPassword)
	if err != nil {
		return "", ErrDBQuery
	}

	// 3. check password input dengan hash di database
	err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	if err != nil {
		return "", ErrWrongPassword
	}

	// 4. generate id jika berhasil
	identifier := utils.GenerateIdentifier(id)

	// 5. Jika berhasil, return nil
	return identifier, nil
}

// CHECK EMAIL
func IsEmailExists(email string) (bool, error) {
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM users WHERE email = ?)"

	err := DB.QueryRow(query, email).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("gagal check email: %v", ErrDBQuery)
	}

	return exists, nil
}
