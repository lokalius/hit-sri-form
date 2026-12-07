package main

import "gofr.dev/pkg/gofr"

func main() {
	app := gofr.New()

	registerEnterpriseRoutes(app)

	app.Run()
}
