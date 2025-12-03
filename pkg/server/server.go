package server

import (
	"fmt"
	"net/http"
	"os"
	"strconv"

	"go1f/pkg/api"
)

func Run() error {
	port := getPort()

	api.Init()

	http.Handle("/", http.FileServer(http.Dir("web")))

	fmt.Printf("Listening on port %d\n", port)

	return http.ListenAndServe(fmt.Sprintf(":%d", port), nil)
}

func getPort() int {
	if envPort := os.Getenv("TODO_PORT"); envPort != "" {
		if port, err := strconv.Atoi(envPort); err == nil {
			return port
		}
	}
	return 7540
}
