package main

import (
	"github.com/MatheusVictorMartins/goStudentsRestAPI/config"
	"github.com/MatheusVictorMartins/goStudentsRestAPI/database"
	"github.com/MatheusVictorMartins/goStudentsRestAPI/routes"
)

func main() {
	config.LoadEnv()
	database.ConectaComBancoDeDados()
	routes.HandleRequests()
}
