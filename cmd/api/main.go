package main

import (
	"TreeComment/db"
	"TreeComment/handlers"
	"log"

	"github.com/wb-go/wbf/ginext"
)

func main() {
	database, err := db.InitDB()
	if err != nil {
		log.Fatalf("Ошибка инициализации базы данных %v", err)
	}
	defer database.Close()

	commentHandler := handlers.NewCommentHandler(database)

	router := ginext.New()

	router.Static("/static", "./static")
	router.GET("/", func(c *ginext.Context) {
		c.Redirect(302, "/static/index.html")
	})
	api := router.Group("/api")
	{
		api.POST("/comments", commentHandler.CreateComment)
		api.GET("/comments", commentHandler.GetComments)
		api.DELETE("/comments/:id", commentHandler.DeleteComment)
		api.GET("/comments/:id/nested", commentHandler.GetAllNestedComments)
	}

	log.Println("Сервер запущен на проту :8080")
	log.Fatal(router.Run(":8080"))
}
