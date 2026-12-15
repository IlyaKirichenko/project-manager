package models

import (
	"database/sql"

	"golang.org/x/crypto/bcrypt"

	"errors"
)

type User struct {
	Id_user    int    `json:"id_user"`
	User_name  string `json:"user_name"`
	Email      string `json:"email"`
	Password   string `json:"-"`
	Admin      bool   `json:"admin"`
	Is_blocked bool   `json:"is_blocked"`
}

func CreateUser(userName, email, password string) (User, error) {

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	if err != nil {
		return User{}, err
	}

	passwordHash := string(hash)

	insertDB, err := db.Exec("INSERT INTO user (user_name, email, password) VALUES (?, ?, ?)", userName, email, passwordHash)

	if err != nil {
		return User{}, err
	}

	newUserId, err := insertDB.LastInsertId()

	if err != nil {
		return User{}, err
	}

	newUser := User{
		Id_user:   int(newUserId),
		User_name: userName,
		Email:     email,
		Password:  passwordHash,
	}

	return newUser, nil
}

func GetUserByEmail(email string) (User, error) {
	var u User

	err := db.QueryRow("SELECT id_user, user_name, email, password, admin, is_blocked FROM user WHERE email = ?", email).Scan(&u.Id_user, &u.User_name, &u.Email, &u.Password, &u.Admin, &u.Is_blocked)

	if err == sql.ErrNoRows {
		return User{}, err
	}
	if err != nil {
		return User{}, err
	}

	return u, nil
}

func GetUserByID(id int) (User, error) {
	var u User

	err := db.QueryRow("SELECT id_user, user_name, email, password, admin, is_blocked FROM user WHERE id_user = ?", id).Scan(&u.Id_user, &u.User_name, &u.Email, &u.Password, &u.Admin, &u.Is_blocked)

	if err == sql.ErrNoRows {
		return User{}, err
	}
	if err != nil {
		return User{}, err
	}

	return u, nil
}

func CheckPassword(user User, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
}

func UpdateUserProfile(userID int, userName, email string) error {
	var exists int
	err := db.QueryRow("SELECT COUNT(*) FROM user WHERE email = ? AND id_user != ?", email, userID).Scan(&exists)
	if err != nil {
		return err
	}
	if exists > 0 {
		return errors.New("Пользователь с таким email уже существует")
	}

	_, err = db.Exec("UPDATE user SET user_name = ?, email = ? WHERE id_user = ?", userName, email, userID)
	return err
}

func UpdateUserPassword(userID int, oldPassword, newPassword string) error {
	user, err := GetUserByID(userID)
	if err == sql.ErrNoRows {
		return errors.New("Пользователь не найден")
	}
	if err != nil {
		return err
	}

	if err := CheckPassword(user, oldPassword); err != nil {
		return errors.New("Неверный текущий пароль")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = db.Exec("UPDATE user SET password = ? WHERE id_user = ?", string(hash), userID)
	return err
}
