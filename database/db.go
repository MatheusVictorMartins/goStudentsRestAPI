package database

import (
	"fmt"
	"log"

	"github.com/MatheusVictorMartins/goStudentsRestAPI/config"
	"github.com/MatheusVictorMartins/goStudentsRestAPI/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	DB  *gorm.DB
	err error
)

func ConectaComBancoDeDados() {
	user := config.GetEnv("DB_USER")
	password := config.GetEnv("DB_PASSWORD")
	name := config.GetEnv("DB_NAME")
	stringDeConexao := fmt.Sprintf("host=localhost user=%s password=%s dbname=%s port=5432 sslmode=disable", user, password, name)
	DB, err = gorm.Open(postgres.Open(stringDeConexao))
	if err != nil {
		log.Panic("Erro ao conectar com banco de dados")
	}
	DB.AutoMigrate(&models.Aluno{})
}
