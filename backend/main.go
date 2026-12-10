package main

import "gofr.dev/pkg/gofr"

func main() {
	app := gofr.New()

	registerUserRoutes(app)
	registerEnterpriseRoutes(app)

	app.Run()
}
