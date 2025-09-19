package handlers

import (
	"github.com/gin-gonic/gin"
	"golang_base_task4/dbutil"
	"golang_base_task4/models"
	"net/http"
	"strconv"
)

// CreateComment 创建评论
func CreateComment(c *gin.Context) {
	var comment models.Comment
	if err := c.ShouldBindJSON(&comment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userId := c.MustGet("user_id").(uint)
	comment.UserID = userId
	postId, _ := strconv.Atoi(c.Param("id"))
	comment.PostID = uint(postId)
	if err := dbutil.DB.Create(&comment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建评论失败"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "评论创建成功"})
}

// GetComments 获取文章评论
func GetComments(c *gin.Context) {
	postId := c.Param("id")
	var comments []models.Comment
	if err := dbutil.DB.Where("post_id = ?", postId).Find(&comments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch comments"})
		return
	}
	c.JSON(http.StatusOK, comments)
}
