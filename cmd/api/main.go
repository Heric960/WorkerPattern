package main

import (
	"log"
	"os"
	"strconv"
	"time"

	"WorkerPattern/internal/handlers"
	"WorkerPattern/internal/models"
	"WorkerPattern/internal/worker"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	dsn := os.Getenv("DB_SOURCE")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Falha ao configurar pool de conexões: ", err)
	}
	sqlDB, err := db.DB()

	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(time.Hour)

	db.AutoMigrate(&models.ImageTask{})

	os.MkdirAll("./uploads", os.ModePerm)

	workerStr := os.Getenv("WORKER_COUNT")
	numWorkers, err := strconv.Atoi(workerStr)
	if err != nil || numWorkers <= 0 {
		numWorkers = 3
	}

	log.Printf("Iniciando %d workers de processamento...", numWorkers)

	jobChan := make(chan models.ImageTask, 100)

	for i := 1; i <= numWorkers; i++ {
		go func(workerID int) {
			for task := range jobChan {
				log.Printf("Worker %d pegou a tarefa %d", workerID, task.ID)
				worker.ProcessImage(db, task)
			}
		}(i)
	}

	h := &handlers.ImageHandler{
		DB:      db,
		JobChan: jobChan,
	}

	r := gin.Default()

	r.MaxMultipartMemory = 8 << 20

	r.StaticFile("/", "./index.html")

	r.POST("/upload", h.Upload)

	r.DELETE("/images/:id", h.DeleteImage)

	r.GET("/status/:id", h.GetStatus)

	r.GET("/gallery", func(c *gin.Context) {
		var tasks []models.ImageTask
		db.Where("status = ?", "completed").Find(&tasks)
		c.JSON(200, tasks)
	})

	r.Static("/view", "./uploads")

	log.Println("Servidor rodando na porta 8080...")
	r.Run(":8080")
}
