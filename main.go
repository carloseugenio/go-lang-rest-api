package main

import (
	"fmt"
	"rest-api-example/server"
)

var (
	appServer server.AppServer
)

func main() {
	appServer.NewAppServer()
	fmt.Printf("Database and API server initialized!")
}
