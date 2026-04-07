package main

import (
	"context"
	"net/http"
	"time"
	"strings"
)

//struct
type Member struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	Email          string `json:"email"`
	Age            int    `json:"age"`
	MembershipType string `json:"membership_type"`
}

//handlers
func (app *application) membersHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {

	case http.MethodGet:
		app.getMembers(w, r)

	case http.MethodPost:
		app.createMember(w, r)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

//GET LIST OF MEMBERS
func (app *application) getMembers(w http.ResponseWriter, r *http.Request) {
	query := `
		SELECT id, name, email, age, membership_type
		FROM members
		ORDER BY id`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var members []Member

	for rows.Next() {
		var m Member
		err := rows.Scan(&m.ID, &m.Name, &m.Email, &m.Age, &m.MembershipType)
		if err != nil {
			app.serverError(w, err)
			return
		}
		members = append(members, m)
	}

	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"members": members}, nil)
	if err != nil {
		app.serverError(w, err)
	}
}

//POST A MEMBER
func (app *application) createMember(w http.ResponseWriter, r *http.Request) {
	var input Member

	err := app.readJSON(w, r, &input)
	if err != nil {
		app.badRequest(w, err.Error())
		return
	}

	// VALIDATION
	v := newValidator()

	v.Check(input.Name != "", "name", "name must be provided")
	v.Check(input.Email != "", "email", "email must be provided")
	v.Check(strings.Contains(input.Email, "@"), "email", "email must be valid")
	v.Check(input.Age > 0, "age", "age must be greater than 0")
	v.Check(input.MembershipType != "", "membership_type", "membership type must be provided")

	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}
	// VALIDATION ENDS HERE

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	err = app.db.QueryRowContext(ctx,
		`INSERT INTO members (name, email, age, membership_type)
		 VALUES ($1,$2,$3,$4) RETURNING id`,
		input.Name, input.Email, input.Age, input.MembershipType,
	).Scan(&input.ID)

	if err != nil {
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, http.StatusCreated, envelope{"member": input}, nil)
}