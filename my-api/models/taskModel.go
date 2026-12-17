package models

import (
	"database/sql"
	"errors"
	"strings"
)

type Task struct {
	Id_task     int    `json:"id_task"`
	Id_project  int    `json:"id_project"`
	Id_user     int    `json:"id_user"`
	Name_task   string `json:"name_task"`
	Id_state    int    `json:"id_state"`
	Date        string `json:"date"`
	Description string `json:"description"`
	User_name   string `json:"user_name"`
}

func CreateTask(requesterID, idProject, idUser, idState int, nameTask, description string) (Task, error) {
	var ownerID int
	err := db.QueryRow("SELECT id_owner FROM project WHERE id_project = ?", idProject).Scan(&ownerID)
	if err == sql.ErrNoRows {
		return Task{}, errors.New("Проект не найден")
	}
	if err != nil {
		return Task{}, err
	}

	member, err := IsProjectMember(idProject, requesterID)
	if err != nil {
		return Task{}, err
	}
	if !member && ownerID != requesterID {
		return Task{}, errors.New("Вы не являетесь участником этого проекта")
	}

	if ownerID != requesterID && idUser != requesterID {
		return Task{}, errors.New("Исполнитель может создавать задачи только для себя")
	}

	assigneeMember, err := IsProjectMember(idProject, idUser)
	if err != nil {
		return Task{}, err
	}
	if !assigneeMember && idUser != ownerID {
		return Task{}, errors.New("Указанный исполнитель не состоит в проекте")
	}

	insertDb, err := db.Exec("INSERT INTO tasks (id_project, id_user, name_task, id_state, date, description) VALUES (?, ?, ?, ?, datetime('now', '+5 hours'), ?)", idProject, idUser, nameTask, idState, description)
	if err != nil {
		return Task{}, err
	}

	newTaskId, err := insertDb.LastInsertId()
	if err != nil {
		return Task{}, err
	}

	newTask := Task{
		Id_task:     int(newTaskId),
		Id_project:  idProject,
		Id_user:     idUser,
		Name_task:   nameTask,
		Id_state:    idState,
		Description: description,
	}

	_ = db.QueryRow("SELECT date FROM tasks WHERE id_task = ?", newTaskId).Scan(&newTask.Date)

	return newTask, nil
}

func UpdateTask(taskID, requesterID, idUser int, nameTask, description string) error {
	var currentAssigneeID, ownerID int
	err := db.QueryRow(
		"SELECT t.id_user, p.id_owner FROM tasks t JOIN project p ON t.id_project = p.id_project WHERE t.id_task = ?",
		taskID,
	).Scan(&currentAssigneeID, &ownerID)
	if err == sql.ErrNoRows {
		return errors.New("Задача не найдена")
	}
	if err != nil {
		return err
	}
	if ownerID != requesterID && currentAssigneeID != requesterID {
		return errors.New("Редактировать задачу может только владелец проекта или её исполнитель")
	}
	if ownerID != requesterID {
		idUser = currentAssigneeID
	}

	_, err = db.Exec("UPDATE tasks SET name_task = ?, description = ?, id_user = ? WHERE id_task = ?", nameTask, description, idUser, taskID)
	return err
}

func GetTaskByID(id, requesterID int, isAdmin bool) (Task, error) {
	var t Task
	var ownerID int
	err := db.QueryRow(
		"SELECT t.id_task, t.id_project, t.id_user, t.name_task, t.id_state, t.date, t.description, p.id_owner FROM tasks t JOIN project p ON t.id_project = p.id_project WHERE t.id_task = ?",
		id,
	).Scan(&t.Id_task, &t.Id_project, &t.Id_user, &t.Name_task, &t.Id_state, &t.Date, &t.Description, &ownerID)
	if err == sql.ErrNoRows {
		return Task{}, err
	}
	if err != nil {
		return Task{}, err
	}

	if !isAdmin && ownerID != requesterID {
		member, err := IsProjectMember(t.Id_project, requesterID)
		if err != nil {
			return Task{}, err
		}
		if !member || t.Id_user != requesterID {
			return Task{}, errors.New("Нет доступа к задаче")
		}
	}

	return t, nil
}

func GetTaskByProjectID(projectID, requesterID int, isAdmin bool, stateID, userID, date, search string) ([]Task, error) {
	var ownerID int
	err := db.QueryRow("SELECT id_owner FROM project WHERE id_project = ?", projectID).Scan(&ownerID)
	if err == sql.ErrNoRows {
		return nil, errors.New("Проект не найден")
	}
	if err != nil {
		return nil, err
	}

	if !isAdmin && ownerID != requesterID {
		member, err := IsProjectMember(projectID, requesterID)
		if err != nil {
			return nil, err
		}
		if !member {
			return nil, errors.New("Нет доступа к проекту")
		}
	}

	tasks := []Task{}

	query := "SELECT t.id_task, t.id_project, t.id_user, t.name_task, t.id_state, t.date, t.description, COALESCE(u.user_name, 'Неизвестно') FROM tasks t LEFT JOIN user u ON t.id_user = u.id_user WHERE t.id_project = ?"
	args := []any{projectID}

	if stateID != "" {
		query += " AND t.id_state = ?"
		args = append(args, stateID)
	}

	if !isAdmin && ownerID != requesterID {
		query += " AND t.id_user = ?"
		args = append(args, requesterID)
	} else if userID != "" {
		query += " AND t.id_user = ?"
		args = append(args, userID)
	}

	if date != "" {
		query += " AND t.date LIKE ?"
		args = append(args, date+"%")
	}

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	q := strings.ToLower(strings.TrimSpace(search))

	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.Id_task, &t.Id_project, &t.Id_user, &t.Name_task, &t.Id_state, &t.Date, &t.Description, &t.User_name); err != nil {
			return nil, err
		}
		if q != "" && !strings.Contains(strings.ToLower(t.Name_task), q) && !strings.Contains(strings.ToLower(t.Description), q) {
			continue
		}
		tasks = append(tasks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}

func UpdateTaskState(taskID, requesterID, stateID int) error {
	var assigneeID, ownerID int
	err := db.QueryRow(
		"SELECT t.id_user, p.id_owner FROM tasks t JOIN project p ON t.id_project = p.id_project WHERE t.id_task = ?",
		taskID,
	).Scan(&assigneeID, &ownerID)
	if err == sql.ErrNoRows {
		return errors.New("Задача не найдена")
	}
	if err != nil {
		return err
	}
	if ownerID != requesterID && assigneeID != requesterID {
		return errors.New("Менять статус задачи может только владелец проекта или её исполнитель")
	}
	_, err = db.Exec("UPDATE tasks SET id_state = ? WHERE id_task = ?", stateID, taskID)
	return err
}

func DeleteTask(taskID, requesterID int) error {
	var assigneeID, ownerID int
	err := db.QueryRow(
		"SELECT t.id_user, p.id_owner FROM tasks t JOIN project p ON t.id_project = p.id_project WHERE t.id_task = ?",
		taskID,
	).Scan(&assigneeID, &ownerID)
	if err == sql.ErrNoRows {
		return errors.New("Задача не найдена")
	}
	if err != nil {
		return err
	}
	if ownerID != requesterID && assigneeID != requesterID {
		return errors.New("Удалить задачу может только владелец проекта или её исполнитель")
	}

	_, err = db.Exec("DELETE FROM tasks WHERE id_task = ?", taskID)
	return err
}
