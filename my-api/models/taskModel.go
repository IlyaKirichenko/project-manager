package models

import (
	"database/sql"
	"errors"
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
	if ownerID != requesterID && idUser != requesterID {
		return Task{}, errors.New("Исполнитель может создавать задачи только для себя")
	}

	insertDb, err := db.Exec("INSERT INTO tasks (id_project, id_user, name_task, id_state, description) VALUES (?, ?, ?, ?, ?)", idProject, idUser, nameTask, idState, description)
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

	err = db.QueryRow("SELECT date FROM tasks WHERE id_task = ?", newTaskId).Scan(&newTask.Date)

	return newTask, nil
}

func UpdateTask(taskID, requesterID, idUser int, nameTask, description string) error {
	var currentAssigneeID, ownerID int
	err := db.QueryRow(
		"SELECT t.id_user, p.id_owner FROM tasks t JOIN project p ON t.id_project = p.id_project WHERE t.id_task = ?", taskID).Scan(&currentAssigneeID, &ownerID)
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

func GetTasks() ([]Task, error) {
	tasks := []Task{}

	rows, err := db.Query("SELECT id_task, id_project, id_user, name_task, id_state, date, description FROM tasks")
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.Id_task, &t.Id_project, &t.Id_user, &t.Name_task, &t.Id_state, &t.Date, &t.Description); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func GetTaskByID(id int) (Task, error) {
	var t Task
	err := db.QueryRow("SELECT id_task, id_project, id_user, name_task, id_state, date, description FROM tasks WHERE id_task = ?", id).Scan(&t.Id_task, &t.Id_project, &t.Id_user, &t.Name_task, &t.Id_state, &t.Date, &t.Description)
	if err == sql.ErrNoRows {
		return Task{}, err
	}
	if err != nil {
		return Task{}, err
	}

	return t, nil
}

func GetTaskByProjectID(projectID int, stateID string) ([]Task, error) {

	tasks := []Task{}

	var rows *sql.Rows
	var err error

	if stateID != "" {
		rows, err = db.Query("SELECT t.id_task, t.id_project, t.id_user, t.name_task, t.id_state, t.date, t.description, u.user_name FROM tasks t LEFT JOIN user u ON t.id_user = u.id_user WHERE t.id_project = ? AND t.id_state = ?", projectID, stateID)
		if err != nil {
			return nil, err
		}
	} else {
		rows, err = db.Query("SELECT t.id_task, t.id_project, t.id_user, t.name_task, t.id_state, t.date, t.description, u.user_name FROM tasks t LEFT JOIN user u ON t.id_user = u.id_user WHERE t.id_project = ?", projectID)
		if err != nil {
			return nil, err
		}
	}

	defer rows.Close()

	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.Id_task, &t.Id_project, &t.Id_user, &t.Name_task, &t.Id_state, &t.Date, &t.Description, &t.User_name); err != nil {
			return nil, err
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
		"SELECT t.id_user, p.id_owner FROM tasks t JOIN project p ON t.id_project = p.id_project WHERE t.id_task = ?", taskID).Scan(&assigneeID, &ownerID)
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
