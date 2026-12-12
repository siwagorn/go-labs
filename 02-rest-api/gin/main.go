package main

import (
	"net/http"
	"rest-api/storage"

	"github.com/gin-gonic/gin"
)

// ใช้ tag binding:"required" เพื่อทำ Validation (คล้าย Zod หรือ Pydantic)
type CreateTaskInput struct {
	Title string `json:"title" binding:"required,min=3"`
}

func main() {
	r := gin.Default() // มาพร้อม Logger และ Recovery Middleware

	r.POST("/tasks", func(c *gin.Context) {
		var input CreateTaskInput
		// แกะ JSON + Validate ในบรรทัดเดียว
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		task, err := storage.AppendTask(input.Title, "gin")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"message": "สร้างสำเร็จ", "task": task})
	})

	r.Run(":8080")
}