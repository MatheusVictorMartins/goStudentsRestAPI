package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func LoadEnv() {
	err := godotenv.Load()
	if err != nil {
		log.Panic("Erro ao carregar o .env: ", err)
	}
}

func GetEnv(key string) string {
	value := os.Getenv(key)
	if key == "" {
		log.Fatal("Key não especificada: ", key)
	}
	return value
}
