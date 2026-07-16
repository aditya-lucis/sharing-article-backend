package controllers

import (
	"net/http"
	"strconv"

	"sharing-vision-backend/config"
	"sharing-vision-backend/dto"
	"sharing-vision-backend/models"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

// 1. Membuat article baru[cite: 2]
func CreateArticle(c *gin.Context) {
	var req dto.PostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"validation_error": err.Error()})
		return
	}

	post := models.Post{
		Title:    req.Title,
		Content:  req.Content,
		Category: req.Category,
		Status:   req.Status,
	}

	config.DB.Create(&post)
	c.JSON(http.StatusOK, gin.H{"message": "Article created successfully", "data": post})
}

// 2. Menampilkan seluruh article dengan paging (limit & offset)[cite: 2]
func GetArticles(c *gin.Context) {
	// PANGGIL "id" BUKAN "limit", karena kita menyesuaikan aturan router Gin
	limitParam := c.Param("id")
	offsetParam := c.Param("offset")

	limit, _ := strconv.Atoi(limitParam)
	offset, _ := strconv.Atoi(offsetParam)

	var posts []models.Post
	config.DB.Limit(limit).Offset(offset).Find(&posts)

	c.JSON(http.StatusOK, posts)
}

// 3. Menampilkan article dengan id yang di-request[cite: 2]
func GetArticleByID(c *gin.Context) {
	id := c.Param("id")
	var post models.Post

	if err := config.DB.First(&post, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Article not found"})
		return
	}

	c.JSON(http.StatusOK, post)
}

// 4. Merubah data article dengan id yang di-request[cite: 2]
func UpdateArticle(c *gin.Context) {
	id := c.Param("id")
	var post models.Post

	if err := config.DB.First(&post, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Article not found"})
		return
	}

	var req dto.PostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := validate.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"validation_error": err.Error()})
		return
	}

	post.Title = req.Title
	post.Content = req.Content
	post.Category = req.Category
	post.Status = req.Status

	config.DB.Save(&post)
	c.JSON(http.StatusOK, gin.H{"message": "Article updated successfully", "data": post})
}

// 5. Menghapus data article dengan id yang di-request[cite: 2]
func DeleteArticle(c *gin.Context) {
	id := c.Param("id")
	var post models.Post

	if err := config.DB.First(&post, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Article not found"})
		return
	}

	// Sesuai dengan best practice sistem dengan status "thrash",
	// kita bisa lakukan soft delete atau ubah status.
	// Jika ingin hard delete: config.DB.Delete(&post)
	// Namun soal mengisyaratkan status "thrash"[cite: 2], jadi kita update statusnya.
	post.Status = "Thrash"
	config.DB.Save(&post)

	c.JSON(http.StatusOK, gin.H{"message": "Article moved to thrash successfully"})
}
