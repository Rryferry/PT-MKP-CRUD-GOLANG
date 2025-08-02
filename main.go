package main

import (
	"crud-jadwal/controllers"
	"crud-jadwal/database"
	"crud-jadwal/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
    r := gin.Default()
    database.ConnectDB()

    r.POST("/login", controllers.Login)

    // Group untuk endpoint yang butuh otorisasi
    authorized := r.Group("/")
    authorized.Use(middleware.AuthMiddleware())

    authorized.GET("/jadwal", controllers.GetAllJadwal)
    authorized.GET("/jadwal/:id", controllers.GetJadwalByID)
    authorized.POST("/jadwal", controllers.CreateJadwal)
    authorized.PUT("/jadwal/:id", controllers.UpdateJadwal)
    authorized.DELETE("/jadwal/:id", controllers.DeleteJadwal)

    r.Run(":8080")
}
