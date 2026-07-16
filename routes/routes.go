package routes

import (
	"sharing-vision-backend/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	r.POST("/article/", controllers.CreateArticle)

	// Ubah :limit menjadi :id agar tidak bentrok dengan rute GET /article/:id di bawahnya
	r.GET("/article/:id/:offset", controllers.GetArticles)

	r.GET("/article/:id", controllers.GetArticleByID)
	r.PUT("/article/:id", controllers.UpdateArticle)
	r.DELETE("/article/:id", controllers.DeleteArticle)
}
