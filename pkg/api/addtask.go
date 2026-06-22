package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"todo/pkg/db"
)

// addTaskHandler добавляет задачу через POST /api/task.
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	if task.Title == "" {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "не указан заголовок задачи"})
		return
	}

	if err := checkDate(&task); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"id": fmt.Sprintf("%d", id)})
}

// checkDate проверяет дату и при необходимости подставляет сегодняшнюю.
func checkDate(task *db.Task) error {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	if task.Date == "" {
		task.Date = today.Format(DateFormat)
		return nil
	}

	t, err := time.Parse(DateFormat, task.Date)
	if err != nil {
		return fmt.Errorf("неверный формат даты: %s", task.Date)
	}

	if task.Repeat != "" {
		next, err := NextDate(today, task.Date, task.Repeat)
		if err != nil {
			return err
		}
		if t.Before(today) {
			task.Date = next
		}
		return nil
	}

	if !t.After(today) {
		task.Date = today.Format(DateFormat)
	}

	return nil
}

// writeJSON отправляет data как JSON в ответ с нужным HTTP-кодом.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
