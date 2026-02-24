package worker

import (
	"WorkerPattern/internal/models"
	"log"
	"path/filepath"

	"github.com/disintegration/imaging"
	"gorm.io/gorm"
)

func ProcessImage(db *gorm.DB, task models.ImageTask) {
	log.Printf("Iniciando processamento da tarefa %d...", task.ID)

	srcPath := filepath.Join("uploads", task.FileName)
	dstPath := filepath.Join("uploads", "thumb_"+task.FileName)

	db.Model(&task).Update("status", "processing")

	src, err := imaging.Open(srcPath)
	if err != nil {
		log.Printf("Erro ao abrir imagem: %v", err)
		db.Model(&task).Update("status", "failed")
		return
	}

	thumbnail := imaging.Thumbnail(src, 200, 200, imaging.Lanczos)

	err = imaging.Save(thumbnail, dstPath)
	if err != nil {
		log.Printf("Erro ao salvar thunbnail: %v", err)
		db.Model(&task).Update("status", "falied")
		return
	}

	db.Model(&task).Update("status", "completed")
	log.Printf("Tarefa %d concluída com sucesso!", task.ID)
}
