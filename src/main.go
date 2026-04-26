package main

import (
	"care4uapi/src/data"
	"care4uapi/src/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	data.ConnectToDB()
	routes.RegisterUserRoutes(r)
	routes.RegisterChatbotRoutes(r)
	routes.InitBot()

	r.Run("127.0.0.1:8080")
}
