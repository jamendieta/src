package server

import "net/http"

type HandleFunc func(c *Context)

func (app *App) Get(path string, handlerFunc func(*Context)) {
	app.mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
		handlerFunc(&Context{
			RWriter: w,
			Request: r,
			ctx:     r.Context(),
		})
	})
	app.handlerCount++
}

func (app *App) Post(path string, handlerFunc func(*Context)) {
	app.mux.HandleFunc("POST "+path, func(w http.ResponseWriter, r *http.Request) {
		handlerFunc(&Context{
			RWriter: w,
			Request: r,
			ctx:     r.Context(),
		})
	})
	app.handlerCount++
}

func (app *App) Put(path string, handlerFunc func(*Context)) {
	app.mux.HandleFunc("PUT "+path, func(w http.ResponseWriter, r *http.Request) {
		handlerFunc(&Context{
			RWriter: w,
			Request: r,
			ctx:     r.Context(),
		})
	})
	app.handlerCount++
}

func (app *App) Delete(path string, handlerFunc func(*Context)) {
	app.mux.HandleFunc("DELETE "+path, func(w http.ResponseWriter, r *http.Request) {
		handlerFunc(&Context{
			RWriter: w,
			Request: r,
			ctx:     r.Context(),
		})
	})
	app.handlerCount++
}
