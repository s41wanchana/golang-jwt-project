package main

import (
	routes "github.com/s41wanchana/golang-auth-project/routes"

	"github.com/gin-gonic/gin"
)

func main() {

	router := gin.Default()

	routes.AuthRoutes(router)
	routes.UserRoutes(router)

	router.Run(":8080")
}
