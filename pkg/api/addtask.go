package api

import (
	"encoding/json"
	"fmt"
	"go1f/pkg/db"
	"net/http"
	"regexp"
	"strconv"
	"time"
)

func addTaskHandler(w http.ResponseWriter, r *http.Request) {

	var task db.Task

	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("invalid JSON: %v", err)})
		return
	}

	if task.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Не указан заголовок задачи"})
		return
	}

	if err := checkAndSetDate(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": fmt.Sprintf("failed to add task: %v", err)})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"id": fmt.Sprintf("%d", id)})
}

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Не указан идентификатор"})
		return
	}
	t, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Задача не найдена"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"id":      fmt.Sprintf("%d", t.ID),
		"date":    t.Date,
		"title":   t.Title,
		"comment": t.Comment,
		"repeat":  t.Repeat,
	})
}

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var reqData map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&reqData); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("invalid JSON: %v", err)})
		return
	}

	idStr, ok := reqData["id"]
	if !ok || idStr == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Не указан идентификатор"})
		return
	}

	var taskID int64
	switch v := idStr.(type) {
	case string:
		if v == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Не указан идентификатор"})
			return
		}
		var err error
		taskID, err = strconv.ParseInt(v, 10, 64)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Неверный формат идентификатора"})
			return
		}
	case float64:
		taskID = int64(v)
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Неверный формат идентификатора"})
		return
	}

	var task db.Task
	task.ID = taskID

	if date, ok := reqData["date"].(string); ok {
		task.Date = date
	}
	if title, ok := reqData["title"].(string); ok {
		task.Title = title
	}
	if comment, ok := reqData["comment"].(string); ok {
		task.Comment = comment
	}
	if repeat, ok := reqData["repeat"].(string); ok {
		task.Repeat = repeat
	}

	if task.ID == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Не указан идентификатор"})
		return
	}
	if task.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Не указан заголовок задачи"})
		return
	}
	if err := checkAndSetDate(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := db.UpdateTask(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Задача не найдена"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{})
}

func doneTaskHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Не указан идентификатор"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Задача не найдена"})
		return
	}

	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Ошибка при удалении задачи"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{})
		return
	}

	now := time.Now()
	next, err := NextDate(now, task.Date, task.Repeat)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("Ошибка вычисления следующей даты: %v", err)})
		return
	}

	if err := db.UpdateDate(next, id); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Ошибка при обновлении задачи"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{})
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Не указан идентификатор"})
		return
	}

	if err := db.DeleteTask(id); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Задача не найдена"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{})
}

func checkAndSetDate(task *db.Task) error {
	fmt.Printf(">>> checkAndSetDate: task.Date = %q (len=%d)\n", task.Date, len(task.Date))
	now := time.Now()

	if task.Date == "" || task.Date == "today" {
		task.Date = now.Format(DateFormat)
		return nil
	}

	/*if len(task.Date) == 10 && task.Date[2] == '.' && task.Date[5] == '.' {
		task.Date = task.Date[6:10] + task.Date[3:5] + task.Date[0:2]
	}
	*/

	if len(task.Date) != 8 || !regexp.MustCompile(`^\d{8}$`).MatchString(task.Date) {
		return fmt.Errorf("invalid date format, expected YYYYMMDD")
	}

	for i := 0; i < 8; i++ {
		if task.Date[i] < '0' || task.Date[i] > '9' {
			return fmt.Errorf("дата представлена в формате, отличном от 20060102")
		}
	}

	t, err := time.Parse(DateFormat, task.Date)
	if err != nil {
		return fmt.Errorf("invalid date: %w", err)
	}

	dateOnly := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	nowOnly := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	if dateOnly.Before(nowOnly) {
		if task.Repeat == "" {
			task.Date = now.Format(DateFormat)
			return nil
		}

		next, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return fmt.Errorf("invalid repeat rule: %v", err)
		}
		task.Date = next
		return nil
	}

	if task.Repeat != "" {
		_, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return fmt.Errorf("invalid repeat rule: %v", err)
		}
	}

	return nil
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		jsonData, _ = json.Marshal(map[string]string{"error": "failed to encode response"})
		status = http.StatusInternalServerError
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	_, _ = w.Write(jsonData)
}
