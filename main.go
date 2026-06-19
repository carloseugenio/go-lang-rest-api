package main

import (
	"log"
	"rest-api-example/server"
)

var (
	appServer server.AppServer
)

func main() {
	// Configure log to show standard flags and the short file name (file.go:line)
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	appServer.NewAppServer()
	log.Printf("Database and API server initialized!")
}
