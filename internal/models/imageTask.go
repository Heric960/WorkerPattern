package models

import "gorm.io/gorm"

type ImageTask struct {
	gorm.Model
	OriginalName string `json:"original_name"`
	FileName     string `json:"file_name"`
	Status       string `json:"status"`
}
