package main

import "shop_api/internal/core/app"

// @title           Shop API
// @version         1.0
// @description     API магазина

// @host      localhost:8080
// @BasePath  /

// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 JWT в формате: Bearer {token}
func main() {
	app.New().Run()
}
