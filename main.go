package main

import (
	"auth-service/https"
	"auth-service/infra"
)

func init() {
	infra.InitConfig()
	infra.MongoDB = infra.InitMongoDB("db.user", "user")
}
func main() {
	https.InitRoutes()
}
