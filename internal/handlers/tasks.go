package handlers

import (
	"RestAPI/internal/models"
	"RestAPI/internal/storage"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Handlers struct{ Store storage.Storage }

func New(s storage.Storage) *Handlers { return &Handlers{Store: s} }

// /tasks (GET, POST)
//func (h *Handlers) TasksCollection(w http.ResponseWriter, r *http.Request) {
// TODO: реализуйте разбор метода, JSON, коды статусов, валидацию

//}

// /tasks/{id} (GET, PUT, DELETE)
//func (h *Handlers) TaskItem(w http.ResponseWriter, r *http.Request) {
// TODO: извлечение id, маршрутизация по методу, ошибки

//}

func (h *Handlers) GetTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.Store.List()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error listing tasks")
	}

	respondWithJSON(w, http.StatusOK, tasks)
}

func (h *Handlers) GetTask(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/tasks/"), "/")

	idStr := pathParts[0]
	taskID, err := strconv.Atoi(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid task ID")
		return
	}

	task, ok := h.Store.Get(taskID)
	if !ok {
		respondWithError(w, http.StatusBadRequest, "Task not found")
		return
	}

	respondWithJSON(w, http.StatusOK, task)

}

func (h *Handlers) CreateTask(w http.ResponseWriter, r *http.Request) {

	var input models.Task

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request data")
		return
	}

	if strings.TrimSpace(input.Title) == "" {
		respondWithError(w, http.StatusBadRequest, "Missing required field: title")
		return
	}
	input.CreateAt = time.Now().Format("2006-01-02 15:04:05")
	task, err := h.Store.Create(input)

	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error creating task")
		return
	}

	respondWithJSON(w, http.StatusCreated, task)

}

func (h *Handlers) DeleteTask(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/tasks/"), "/")

	idStr := pathParts[0]
	taskID, err := strconv.Atoi(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid task ID")
		return
	}
	err = h.Store.Delete(taskID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondWithError(w, http.StatusNotFound, err.Error())
		} else {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"result": "success"})

}

func (h *Handlers) UpdateTask(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/tasks/"), "/")

	idStr := pathParts[0]
	taskID, err := strconv.Atoi(idStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid task ID")
		return
	}

	var input models.Task
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request data")
		return
	}

	if strings.TrimSpace(input.Title) == "" {
		respondWithError(w, http.StatusBadRequest, "Missing required field: title")
		return
	}
	task, err := h.Store.Update(taskID, input)

	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondWithError(w, http.StatusNotFound, err.Error())
		} else {
			respondWithError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	respondWithJSON(w, http.StatusOK, task)

}

func respondWithJSON(w http.ResponseWriter, code int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(data)
}

func respondWithError(w http.ResponseWriter, statusCode int, message string) {
	respondWithJSON(w, statusCode, map[string]string{"error": message})
}
