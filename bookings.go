package main

import (
	"context"
	"net/http"
	"time"
	"strings"
)

//struct
type Booking struct {
	ID       int `json:"id"`
	MemberID int `json:"member_id"`
	ClassID  int `json:"class_id"`
	BookedAt time.Time `json:"booked_at"`
}

func (app *application) bookingsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		app.getBookings(w, r)
	case http.MethodPost:
		app.createBooking(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

//GET BOOKINGs
func (app *application) getBookings(w http.ResponseWriter, r *http.Request) {
	query := `
		SELECT id, member_id, class_id, booked_at
		FROM bookings
		ORDER BY id`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var bookings []Booking

	for rows.Next() {
		var b Booking
		err := rows.Scan(&b.ID, &b.MemberID, &b.ClassID, &b.BookedAt)
		if err != nil {
			app.serverError(w, err)
			return
		}
		bookings = append(bookings, b)
	}

	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"bookings": bookings}, nil)
	if err != nil {
		app.serverError(w, err)
	}
}

//POST a booking

func (app *application) createBooking(w http.ResponseWriter, r *http.Request) {
	var input Booking

	err := app.readJSON(w, r, &input)
	if err != nil {
		app.badRequest(w, err.Error())
		return
	}

	// BASIC VALIDATION FIRST
	v := newValidator()

	v.Check(input.MemberID > 0, "member_id", "member_id must be provided and valid")
	v.Check(input.ClassID > 0, "class_id", "class_id must be provided and valid")

	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	// CONTEXT 
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	//  CHECK MEMBER EXISTS
	var exists bool

	err = app.db.QueryRowContext(ctx,
		"SELECT EXISTS(SELECT 1 FROM members WHERE id=$1)",
		input.MemberID,
	).Scan(&exists)

	if err != nil {
		app.serverError(w, err)
		return
	}

	if !exists {
		v.Errors["member_id"] = "member does not exist"
	}

	// CHECK CLASS EXISTS
	err = app.db.QueryRowContext(ctx,
		"SELECT EXISTS(SELECT 1 FROM classes WHERE id=$1)",
		input.ClassID,
	).Scan(&exists)

	if err != nil {
		app.serverError(w, err)
		return
	}

	if !exists {
		v.Errors["class_id"] = "class does not exist"
	}

	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	// CHECK CAPACITY
	var capacity, booked int

	err = app.db.QueryRowContext(ctx, `
		SELECT capacity,
		       (SELECT COUNT(*) FROM bookings WHERE class_id = $1)
		FROM classes
		WHERE id = $1
	`, input.ClassID).Scan(&capacity, &booked)

	if err != nil {
		app.serverError(w, err)
		return
	}

	if booked >= capacity {
		v.Errors["class_id"] = "class is already full"
	}

	if !v.Valid() {
		app.failedValidation(w, v.Errors)
		return
	}

	//  INSERT
	query := `
		INSERT INTO bookings (member_id, class_id)
		VALUES ($1, $2)
		RETURNING id`

	err = app.db.QueryRowContext(ctx, query,
		input.MemberID,
		input.ClassID,
	).Scan(&input.ID)

	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			app.failedValidation(w, map[string]string{
			"booking": "member already booked for this class",
			})
			return
		}
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, http.StatusCreated, envelope{"booking": input}, nil)
}