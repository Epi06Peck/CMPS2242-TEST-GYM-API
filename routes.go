package main

import "net/http"

func (app *application) routes() http.Handler {
    mux := http.NewServeMux()

	mux.HandleFunc("GET /health", app.health)
	mux.HandleFunc("GET /headers", app.echoHeaders)

    mux.HandleFunc("/members", app.membersHandler)
	mux.HandleFunc("/classes", app.classesHandler)
	mux.HandleFunc("/bookings", app.bookingsHandler)

    return mux
}