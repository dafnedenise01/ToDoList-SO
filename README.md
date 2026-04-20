# ToDoList — Aplicación Web en Go

Este proyecto es una aplicación web para la gestión de tareas (ToDo List), desarrollada utilizando Go, el generador de vistas Templ y SQLC para el acceso tipado a la base de datos.
La aplicación permite crear, listar, editar y eliminar tareas de manera sencilla a través de una interfaz web.

---

## Tecnologías utilizadas

* Go 1.22+
* Templ (generación de plantillas tipadas)
* SQLC (queries a la base de datos con tipado estático)
* PostgreSQL (motor recomendado)
* HTML y CSS para la interfaz

---

## Funcionalidades principales

* Crear nuevas tareas.
* Listar todas las tareas almacenadas.
* Editar título, descripción y estado de cada tarea.
* Eliminar tareas.
* Diseño responsivo con estilos personalizados.

---

## Estructura del proyecto

```
/ToDoList
│
├── main.go
│
├── handlers/
│   └── task.go
│
├── views/
│   ├── layout.templ
│   ├── index.templ
│   ├── entity_list.templ
│   ├── entity_form.templ
│   └── edit.templ
│
├── repository/
│   ├── queries.sql
│   └── models.sql.go (generado por sqlc)
│
├── static/
│   └── estilos.css
│
└── go.mod
```

---

## Base de datos

La tabla utilizada es:

```sql
CREATE TABLE tasks (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'Pendiente',
    created_at TIMESTAMP NOT NULL DEFAULT now()
);
```

SQLC genera automáticamente las funciones:

* `CreateTask`
* `ListTasks`
* `GetTask`
* `UpdateTask`
* `DeleteTask`

---

## Endpoints principales

| Método | Ruta           | Descripción           |
| ------ | -------------- | --------------------- |
| GET    | `/`            | Listado de tareas     |
| POST   | `/`            | Crear una nueva tarea |
| GET    | `/edit/{id}`   | Formulario de edición |
| POST   | `/update/{id}` | Actualizar una tarea  |
| POST   | `/delete/{id}` | Eliminar una tarea    |

---

## Instalación y ejecución

### 1. Clonar el repositorio

```bash
git clone <url-del-repositorio>
cd ToDoList
```

### 2. Instalar dependencias

```bash
go mod tidy
```

### 3. Generar vistas (Templ)

```bash
templ generate
```

### 4. Generar código SQLC

```bash
sqlc generate
```

### 5. Ejecutar el servidor

```bash
go run main.go
```

El servidor se iniciará en:

```
http://localhost:8080
```

---

## Hoja de estilos

El proyecto utiliza un archivo `static/estilos.css` con un diseño moderno basado en colores rosados, fondos gradientes y tarjetas animadas para las tareas.

---

## Estructura de handlers

Los handlers se encuentran unificados dentro de `task.go` mediante un router manual:

* `Home` → muestra las tareas
* `Create` → crea una nueva tarea
* `Edit` → muestra formulario de edición
* `Update` → procesa la edición
* `Delete` → elimina una tarea
* `Router` → distribuye las rutas según método HTTP

---

## Autor

**Dafne Denise** 

---