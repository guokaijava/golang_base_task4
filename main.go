package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"golang_base_task4/dbutil"
	"golang_base_task4/handlers"
	"golang_base_task4/middleware"
	"log"
)

func main() {
	config := dbutil.InitDB()
	// 初始化Gin
	router := gin.Default()
	router.Use(middleware.Logger())
	router.Use(middleware.RecoveryLogger())
	router.Use(middleware.CorsMiddleware())

	blog := router.Group("/blog")
	blog.Use(middleware.AuthMiddleware())
	{
		blog.POST("/posts", handlers.CreatePost)
		blog.GET("/posts", handlers.GetPosts)
		blog.GET("/posts/:id", handlers.GetPost)
		blog.PUT("/posts/:id", handlers.UpdatePost)
		blog.DELETE("/posts/:id", handlers.DeletePost)
		blog.POST("/posts/:id/comments", handlers.CreateComment)
		blog.GET("/posts/:id/comments", handlers.GetComments)
	}

	user := router.Group("/user")
	{
		user.POST("/register", handlers.Register)
		user.POST("/login", handlers.Login)
	}

	// 启动服务
	address := fmt.Sprintf("%s:%d", config.Server.Address, config.Server.Port)
	fmt.Printf(address)
	if err := router.Run(address); err != nil {
		log.Fatal("服务器启动失败:", err)
	}
}
