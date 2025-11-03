package main

import (
	"simple-gateway/https"
	"simple-gateway/infra"
)

func init() {
	infra.InitConfig()
	infra.MongoDB = infra.InitMongoDB("db.user", "user")
}
func main() {
	https.InitRoutes()
}
