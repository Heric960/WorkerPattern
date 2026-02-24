package handlers

import (
	"WorkerPattern/internal/models"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ImageHandler struct {
	DB      *gorm.DB
	JobChan chan models.ImageTask
}

func (h *ImageHandler) Upload(c *gin.Context) {
	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Arquivo não encontrado"})
		return
	}

	if file.Size > 8<<20 {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "Arquivo muito grende (máx 8MB)"})
	}

	ext := filepath.Ext(file.Filename)
	newFileName := uuid.New().String() + ext
	dst := filepath.Join("uploads", newFileName)

	if err := c.SaveUploadedFile(file, dst); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao salvar arquivo"})
		return
	}

	task := models.ImageTask{
		OriginalName: file.Filename,
		FileName:     newFileName,
		Status:       "pending",
	}

	if err := h.DB.Create(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Falha ao criar tarefa"})
		return
	}

	h.JobChan <- task

	c.JSON(http.StatusAccepted, gin.H{
		"message":  "Upload concluído! Processamento iniciado.",
		"task_id":  task.ID,
		"filename": newFileName,
	})
}

func (h *ImageHandler) GetStatus(c *gin.Context) {
	id := c.Param("id")
	var task models.ImageTask

	if err := h.DB.First(&task, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tarefa não encontrada"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":            task.ID,
		"original_name": task.OriginalName,
		"status":        task.Status,
		"first_name":    task.FileName,
	})
}

func (h *ImageHandler) DeleteImage(c *gin.Context) {
	id := c.Param("id")
	var task models.ImageTask

	if err := h.DB.First(&task, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Imagem não encontrada"})
		return
	}

	_ = os.Remove(filepath.Join("uploads", task.FileName))
	_ = os.Remove(filepath.Join("uploads", "thumb_"+task.FileName))

	h.DB.Unscoped().Delete(&task)

	c.JSON(http.StatusOK, gin.H{"message": "Imagen e arquivos removidos com sucesso!"})
}
