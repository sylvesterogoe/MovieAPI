package main

import (
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func (app *application) routes() http.Handler {
	router := httprouter.New()
	router.NotFound = http.HandlerFunc(app.notFoundResponse)
	router.MethodNotAllowed = http.HandlerFunc(app.methodNotAllowedResponse)

	router.HandlerFunc(http.MethodGet, "/v1/healthcheck", app.healthcheckHandler)
	router.HandlerFunc(http.MethodGet, "/v1/movies", app.listMoviesHandler)
	router.HandlerFunc(http.MethodGet, "/v1/movie/:id", app.showMovieHandler)
	router.HandlerFunc(http.MethodPost, "/v1/movie", app.createMovieHandler)
	router.HandlerFunc(http.MethodPatch, "/v1/movie/:id", app.updateMovieHandler)
	router.HandlerFunc(http.MethodDelete, "/v1/movie/:id", app.deleteMovieHandler)

	router.HandlerFunc(http.MethodPost, "/v1/user", app.registerUserHandler)
	router.HandlerFunc(http.MethodPut, "/v1/user/activate", app.activateUserHandler)
	router.HandlerFunc(http.MethodPost, "/v1/token/authentication", app.createAuthenticationTokenHandler)

	return app.recoverPanic(app.rateLimit(app.authenticate(router)))
}