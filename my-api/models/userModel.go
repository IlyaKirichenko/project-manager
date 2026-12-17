package models

import (
	"database/sql"

	"golang.org/x/crypto/bcrypt"

	"errors"

	"log"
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

	var exists int
	err := db.QueryRow("SELECT COUNT(*) FROM user WHERE email = ?", email).Scan(&exists)
	if err != nil {
		return User{}, err
	}
	if exists > 0 {
		return User{}, errors.New("Пользователь с таким email уже существует")
	}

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

func GetAllUsers() ([]User, error) {
	users := []User{}

	rows, err := db.Query("SELECT id_user, user_name, email, admin, is_blocked FROM user ORDER BY id_user")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var u User
		if err := rows.Scan(&u.Id_user, &u.User_name, &u.Email, &u.Admin, &u.Is_blocked); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func CreateUserByAdmin(userName, email, password string, isAdmin bool) (User, error) {
	var exists int
	err := db.QueryRow("SELECT COUNT(*) FROM user WHERE email = ?", email).Scan(&exists)
	if err != nil {
		return User{}, err
	}
	if exists > 0 {
		return User{}, errors.New("Пользователь с таким email уже существует")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, err
	}

	res, err := db.Exec(
		"INSERT INTO user (user_name, email, password, admin) VALUES (?, ?, ?, ?)",
		userName, email, string(hash), isAdmin,
	)
	if err != nil {
		return User{}, err
	}

	newID, err := res.LastInsertId()
	if err != nil {
		return User{}, err
	}

	return User{
		Id_user:    int(newID),
		User_name:  userName,
		Email:      email,
		Admin:      isAdmin,
		Is_blocked: false,
	}, nil
}

func SetUserBlocked(targetUserID, adminID int, blocked bool) error {
	if targetUserID == adminID {
		return errors.New("Нельзя заблокировать самого себя")
	}

	res, err := db.Exec("UPDATE user SET is_blocked = ? WHERE id_user = ?", blocked, targetUserID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return errors.New("Пользователь не найден")
	}
	return nil
}

func SetUserAdmin(targetUserID, adminID int, isAdmin bool) error {
	if targetUserID == adminID {
		return errors.New("Нельзя изменить роль самому себе")
	}

	res, err := db.Exec("UPDATE user SET admin = ? WHERE id_user = ?", isAdmin, targetUserID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return errors.New("Пользователь не найден")
	}
	return nil
}

func DeleteUser(targetUserID, adminID int) error {
	if targetUserID == adminID {
		return errors.New("Нельзя удалить самого себя")
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("DELETE FROM tasks WHERE id_project IN (SELECT id_project FROM project WHERE id_owner = ?)", targetUserID); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM users_in_project WHERE id_project IN (SELECT id_project FROM project WHERE id_owner = ?)", targetUserID); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM project WHERE id_owner = ?", targetUserID); err != nil {
		return err
	}
	if _, err := tx.Exec("UPDATE tasks SET id_user = (SELECT id_owner FROM project WHERE project.id_project = tasks.id_project) WHERE id_user = ?", targetUserID); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM users_in_project WHERE id_users = ?", targetUserID); err != nil {
		return err
	}

	res, err := tx.Exec("DELETE FROM user WHERE id_user = ?", targetUserID)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return errors.New("Пользователь не найден")
	}

	return tx.Commit()
}

func SeedAdmin() {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM user WHERE admin = 1").Scan(&count)
	if err != nil {
		log.Println("Ошибка проверки администратора:", err)
		return
	}
	if count > 0 {
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte("admin"), bcrypt.DefaultCost)
	if err != nil {
		log.Println("Ошибка хэширования пароля администратора:", err)
		return
	}

	_, err = db.Exec(
		"INSERT INTO user (user_name, email, password, admin) VALUES (?, ?, ?, 1)",
		"admin", "admin@mail.com", string(hash),
	)
	if err != nil {
		log.Println("Ошибка создания администратора по умолчанию:", err)
		return
	}

	log.Println("Создан администратор по умолчанию: email: admin@mail.com / password: admin")
}

func AdminUpdateUser(targetUserID int, userName, email, newPassword string) error {
	var exists int
	err := db.QueryRow("SELECT COUNT(*) FROM user WHERE email = ? AND id_user != ?", email, targetUserID).Scan(&exists)
	if err != nil {
		return err
	}
	if exists > 0 {
		return errors.New("Пользователь с таким email уже существует")
	}

	var res sql.Result
	if newPassword != "" {
		hash, hashErr := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
		if hashErr != nil {
			return hashErr
		}
		res, err = db.Exec(
			"UPDATE user SET user_name = ?, email = ?, password = ? WHERE id_user = ?",
			userName, email, string(hash), targetUserID,
		)
	} else {
		res, err = db.Exec(
			"UPDATE user SET user_name = ?, email = ? WHERE id_user = ?",
			userName, email, targetUserID,
		)
	}
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return errors.New("Пользователь не найден")
	}
	return nil
}
