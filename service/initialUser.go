package service

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// ambil data user berdasarkan ID
func InitialUser(userID int) (User, error) {
	var user User
	query := "SELECT id, name, email FROM users WHERE id = ? LIMIT 1"
	err := DB.QueryRow(query, userID).Scan(&user.ID, &user.Name, &user.Email)
	if err != nil {
		return User{}, err
	}
	return user, nil
}
