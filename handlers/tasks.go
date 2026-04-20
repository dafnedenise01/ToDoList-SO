package handlers

import (
    "ToDoList/repository"
    "ToDoList/views"
    "context"
    "net/http"
    "strconv"
    "strings"
)

type TaskHandler struct {
    Repo *repository.Queries
}

func NewTaskHandler(repo *repository.Queries) *TaskHandler {
    return &TaskHandler{Repo: repo}
}

// GET "/"
func (h *TaskHandler) Home(w http.ResponseWriter, r *http.Request) {
    ctx := context.Background()

    tasks, err := h.Repo.ListTasks(ctx)
    if err != nil {
        http.Error(w, "Error al obtener tareas", http.StatusInternalServerError)
        return
    }

    page := views.IndexPage(tasks)
    w.Header().Set("Content-Type", "text/html; charset=utf-8")
    page.Render(ctx, w)
}

// POST "/tasks"
func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
    ctx := context.Background()

    title := r.FormValue("title")
    desc := r.FormValue("description")

    if title == "" {
        http.Error(w, "El título no puede estar vacío", http.StatusBadRequest)
        return
    }

    _, err := h.Repo.CreateTask(ctx, repository.CreateTaskParams{
        Title:       title,
        Description: desc,
        Status:      "Pendiente",
    })
    if err != nil {
        http.Error(w, "Error al crear tarea", http.StatusInternalServerError)
        return
    }

    http.Redirect(w, r, "/", http.StatusSeeOther)
}

// POST "/delete/{id}"
func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
    ctx := context.Background()

    parts := strings.Split(r.URL.Path, "/")
    if len(parts) != 3 {
        http.Error(w, "Ruta inválida", http.StatusBadRequest)
        return
    }

    id, err := strconv.Atoi(parts[2])
    if err != nil {
        http.Error(w, "ID inválido", http.StatusBadRequest)
        return
    }

    _ = h.Repo.DeleteTask(ctx, int32(id))

    http.Redirect(w, r, "/", http.StatusSeeOther)
}

// GET "/edit/{id}"
func (h *TaskHandler) Edit(w http.ResponseWriter, r *http.Request) {
    ctx := context.Background()

    parts := strings.Split(r.URL.Path, "/")
    if len(parts) != 3 {
        http.Error(w, "Ruta inválida", http.StatusBadRequest)
        return
    }

    id, err := strconv.Atoi(parts[2])
    if err != nil {
        http.Error(w, "ID inválido", http.StatusBadRequest)
        return
    }

    task, err := h.Repo.GetTask(ctx, int32(id))
    if err != nil {
        http.Error(w, "No se encontró la tarea", http.StatusNotFound)
        return
    }

    page := views.EditPage(task)
    w.Header().Set("Content-Type", "text/html; charset=utf-8")
    page.Render(ctx, w)
}

// POST "/update/{id}"
func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
    ctx := context.Background()

    parts := strings.Split(r.URL.Path, "/")
    if len(parts) != 3 {
        http.Error(w, "Ruta inválida", http.StatusBadRequest)
        return
    }

    id, err := strconv.Atoi(parts[2])
    if err != nil {
        http.Error(w, "ID inválido", http.StatusBadRequest)
        return
    }

    title := r.FormValue("title")
    desc := r.FormValue("description")
    status := r.FormValue("status")

    if title == "" {
        http.Error(w, "El título no puede estar vacío", http.StatusBadRequest)
        return
    }

    _, err = h.Repo.UpdateTask(ctx, repository.UpdateTaskParams{
        Title:       title,
        Description: desc,
        Status:      status,
        ID:          int32(id),
    })
    if err != nil {
        http.Error(w, "Error al actualizar la tarea", http.StatusInternalServerError)
        return
    }

    http.Redirect(w, r, "/", http.StatusSeeOther)
}


func (h *TaskHandler) Router(w http.ResponseWriter, r *http.Request) {

    switch r.Method {

    case http.MethodGet:
        if r.URL.Path == "/" {
            h.Home(w, r)
            return
        }

        if strings.HasPrefix(r.URL.Path, "/edit/") {
            h.Edit(w, r)
            return
        }

        http.NotFound(w, r)

    case http.MethodPost:
        if r.URL.Path == "/" {
            h.Create(w, r)
            return
        }

        if strings.HasPrefix(r.URL.Path, "/update/") {
            h.Update(w, r)
            return
        }

        if strings.HasPrefix(r.URL.Path, "/delete/") {
            h.Delete(w, r)
            return
        }

        http.NotFound(w, r)

    default:
        http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
    }
}
