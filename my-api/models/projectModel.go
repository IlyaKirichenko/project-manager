package models

import (
	"database/sql"
	"errors"
	"time"
)

type Project struct {
	Id_project   int    `json:"id_project"`
	Id_owner     int    `json:"id_owner"`
	Owner_name   string `json:"owner_name"`
	Name_project string `json:"name_project"`
	Description  string `json:"description_project"`
	Deadline     string `json:"deadline"`
}

func IsProjectMember(projectID, userID int) (bool, error) {
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM users_in_project WHERE id_project = ? AND id_users = ?", projectID, userID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func CreateProject(IdOwner int, nameProject, description, deadline string) (Project, error) {
	today := time.Now().Format("2006-01-02")
	if deadline < today {
		return Project{}, errors.New("Срок сдачи не может быть раньше сегодняшней даты")
	}

	tx, err := db.Begin()
	if err != nil {
		return Project{}, err
	}
	defer tx.Rollback()

	insertDb, err := tx.Exec("INSERT INTO project (id_owner, name_project, description_project, deadline) VALUES (?, ?, ?, ?)", IdOwner, nameProject, description, deadline)
	if err != nil {
		return Project{}, err
	}

	newProjectId, err := insertDb.LastInsertId()
	if err != nil {
		return Project{}, err
	}

	_, err = tx.Exec("INSERT INTO users_in_project (id_project, id_users) VALUES (?, ?)", newProjectId, IdOwner)
	if err != nil {
		return Project{}, err
	}

	newProject := Project{
		Id_project:   int(newProjectId),
		Id_owner:     IdOwner,
		Name_project: nameProject,
		Description:  description,
		Deadline:     deadline,
	}

	if err := tx.Commit(); err != nil {
		return Project{}, err
	}

	return newProject, nil
}

func UpdateProject(projectID, requesterID int, nameProject, description, deadline string) error {
	var ownerID int
	var currentDeadline string
	err := db.QueryRow("SELECT id_owner, deadline FROM project WHERE id_project = ?", projectID).Scan(&ownerID, &currentDeadline)
	if err == sql.ErrNoRows {
		return errors.New("Проект не найден")
	}
	if err != nil {
		return err
	}
	if ownerID != requesterID {
		return errors.New("Редактировать проект может только его владелец")
	}

	today := time.Now().Format("2006-01-02")
	if deadline != currentDeadline && deadline < today {
		return errors.New("Срок сдачи не может быть раньше сегодняшней даты")
	}

	_, err = db.Exec(
		"UPDATE project SET name_project = ?, description_project = ?, deadline = ? WHERE id_project = ?",
		nameProject, description, deadline, projectID,
	)
	return err
}

func GetProjectsByUserID(userID int) ([]Project, error) {
	projects := []Project{}

	rows, err := db.Query("SELECT p.id_project, p.id_owner, COALESCE(u.user_name, 'Неизвестно'), p.name_project, p.description_project, p.deadline FROM project p JOIN users_in_project uip ON p.id_project = uip.id_project LEFT JOIN user u ON p.id_owner = u.id_user WHERE uip.id_users = ?", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.Id_project, &p.Id_owner, &p.Owner_name, &p.Name_project, &p.Description, &p.Deadline); err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return projects, nil
}

func GetProjectUsers(projectID, requesterID int, isAdmin bool) ([]User, error) {
	if !isAdmin {
		member, err := IsProjectMember(projectID, requesterID)
		if err != nil {
			return nil, err
		}
		if !member {
			return nil, errors.New("Нет доступа к проекту")
		}
	}

	users := []User{}

	rows, err := db.Query("SELECT u.id_user, u.user_name, u.email FROM user u JOIN users_in_project uip ON u.id_user = uip.id_users WHERE uip.id_project = ?", projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var u User
		if err := rows.Scan(&u.Id_user, &u.User_name, &u.Email); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func AddUserToProject(projectID, requesterID int, email string) error {
	var ownerID int
	err := db.QueryRow("SELECT id_owner FROM project WHERE id_project = ?", projectID).Scan(&ownerID)
	if err == sql.ErrNoRows {
		return errors.New("Проект не найден")
	}
	if err != nil {
		return err
	}
	if ownerID != requesterID {
		return errors.New("Добавлять участников может только владелец проекта")
	}

	var userID int
	err = db.QueryRow("SELECT id_user FROM user WHERE email = ?", email).Scan(&userID)
	if err == sql.ErrNoRows {
		return errors.New("Пользователь с таким email не найден")
	}
	if err != nil {
		return err
	}

	var exists int
	err = db.QueryRow("SELECT COUNT(*) FROM users_in_project WHERE id_project = ? AND id_users = ?", projectID, userID).Scan(&exists)
	if err != nil {
		return err
	}
	if exists > 0 {
		return errors.New("Пользователь уже добавлен в проект")
	}

	_, err = db.Exec("INSERT INTO users_in_project (id_project, id_users) VALUES (?, ?)", projectID, userID)
	return err
}

func DeleteProject(projectID, userID int) error {
	var ownerID int
	err := db.QueryRow("SELECT id_owner FROM project WHERE id_project = ?", projectID).Scan(&ownerID)
	if err == sql.ErrNoRows {
		return errors.New("Проект не найден")
	}
	if err != nil {
		return err
	}
	if ownerID != userID {
		return errors.New("Удалить проект может только его владелец")
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("DELETE FROM tasks WHERE id_project = ?", projectID); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM users_in_project WHERE id_project = ?", projectID); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM project WHERE id_project = ?", projectID); err != nil {
		return err
	}

	return tx.Commit()
}

func RemoveUserFromProject(projectID, targetUserID, requesterID int) error {
	var ownerID int
	err := db.QueryRow("SELECT id_owner FROM project WHERE id_project = ?", projectID).Scan(&ownerID)
	if err == sql.ErrNoRows {
		return errors.New("Проект не найден")
	}
	if err != nil {
		return err
	}
	if ownerID != requesterID {
		return errors.New("Удалять участников может только владелец проекта")
	}
	if targetUserID == ownerID {
		return errors.New("Нельзя удалить владельца проекта")
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("UPDATE tasks SET id_user = ? WHERE id_project = ? AND id_user = ?", ownerID, projectID, targetUserID); err != nil {
		return err
	}
	if _, err := tx.Exec("DELETE FROM users_in_project WHERE id_project = ? AND id_users = ?", projectID, targetUserID); err != nil {
		return err
	}

	return tx.Commit()
}

func GetAllProjects() ([]Project, error) {
	projects := []Project{}

	rows, err := db.Query("SELECT p.id_project, p.id_owner, COALESCE(u.user_name, 'Неизвестно'), p.name_project, p.description_project, p.deadline FROM project p LEFT JOIN user u ON p.id_owner = u.id_user ORDER BY p.id_project DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.Id_project, &p.Id_owner, &p.Owner_name, &p.Name_project, &p.Description, &p.Deadline); err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return projects, nil
}
