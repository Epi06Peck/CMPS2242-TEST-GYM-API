package main

import (
	"context"
	"net/http"
	"time"
)

type Class struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Instructor  string    `json:"instructor"`
	Capacity    int       `json:"capacity"`
	ScheduledAt time.Time `json:"scheduled_at"`
}

func (app *application) classesHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		app.getClasses(w, r)
	case http.MethodPost:
		app.createClass(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

//GET CLASSES
func (app *application) getClasses(w http.ResponseWriter, r *http.Request) {
	query := `
		SELECT id, name, instructor, capacity, scheduled_at
		FROM classes
		ORDER BY id`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var classes []Class

	for rows.Next() {
		var c Class
		err := rows.Scan(&c.ID, &c.Name, &c.Instructor, &c.Capacity, &c.ScheduledAt)
		if err != nil {
			app.serverError(w, err)
			return
		}
		classes = append(classes, c)
	}

	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"classes": classes}, nil)
	if err != nil {
		app.serverError(w, err)
	}
}

//post a class
func (app *application) createClass(w http.ResponseWriter, r *http.Request) {
	var input Class

	err := app.readJSON(w, r, &input)
	if err != nil {
		app.badRequest(w, err.Error())
		return
	}
	// VALIDATION
	v := newValidator()

	v.Check(input.Name != "", "name", "name must be provided")
	v.Check(input.Instructor != "", "instructor", "instructor required")
	v.Check(input.Capacity > 0, "capacity", "capacity must be > 0")
	v.Check(!input.ScheduledAt.IsZero(), "scheduled_at", "must provide valid date")

	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	// validation ends HERE
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	query := `
		INSERT INTO classes (name, instructor, capacity, scheduled_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id`

	err = app.db.QueryRowContext(ctx, query,
		input.Name,
		input.Instructor,
		input.Capacity,
		input.ScheduledAt,
	).Scan(&input.ID)

	if err != nil {
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, http.StatusCreated, envelope{"class": input}, nil)
}