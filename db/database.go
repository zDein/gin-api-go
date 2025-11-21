package db

import (
	"log"

	models "github.com/zdein/gin-api-go/Models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	DB  *gorm.DB
	err error
	dsn string
)

func DatabaseConnection() {

	dsn = "host=localhost user=postgres password=123456 dbname=root port=5432 sslmode=disable"
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Panic("Não foi possível carregar a base de dados! Erro: ", err)
	}

	log.Println("Conectado na base de dados!")

	DB.AutoMigrate(&models.Pessoa{})
}
