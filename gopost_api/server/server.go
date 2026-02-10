package server

import (
	"fmt"
	"log"
	"net/http"
	"strings"
)

type App struct {
	mux          *http.ServeMux
	handlerCount int
}

func NewApp() *App {
	return &App{
		mux:          http.NewServeMux(),
		handlerCount: 0,
	}
}

func (app *App) RunServer(port string) error {
	app.printBanner(port)

	server := &http.Server{
		Addr:    port,
		Handler: app.mux,
	}
	log.Println("Starting server on", port)
	err := server.ListenAndServe()
	return err
}
func (app *App) printBanner(port string) {
	urlBase := "http://localhost" + port
	handlerCount := fmt.Sprintf("%d", app.handlerCount)

	fmt.Println("---------------------------")
	fmt.Printf("| %s |\n", textCenter("GoPost API", 25))
	fmt.Printf("| %s |\n", textCenter("Running on "+urlBase, 25))
	fmt.Printf("| %s |\n", textCenter("Handlers: "+handlerCount, 25))
	fmt.Println("---------------------------")
}

func textCenter(text string, width int) string {
	if len(text) >= width {
		return text[:width]
	}
	padding := (width - len(text)) / 2
	return strings.Repeat(" ", padding) + text + strings.Repeat(" ", width-len(text)-padding)
}
