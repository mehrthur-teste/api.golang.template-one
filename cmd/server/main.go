package main

import "github.com/mehrthur-teste/api.golang.template-one/configs"

func main() {
	// Entry point for the server application
	config, _ := configs.LoadConfig(".")
	println(config.Host)
	println(config.Port)
	println(config.DBHost)
	println(config.DBName)
	println(config.DBUser)
	println(config.DBPassword)
	println(config.DBPort)
	println(config.JWTSecret)
	println(config.JWTExpiresIn)

}
