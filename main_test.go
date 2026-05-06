package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/MatheusVictorMartins/goStudentsRestAPI/controllers"
	"github.com/gin-gonic/gin"
)

func SetupRotasTeste() *gin.Engine {
	rotas := gin.Default()
	return rotas
}

// func TestFalho(t *testing.T) { // Esse é uma falha de propósito com fins de entender como funciona no Go
// 	t.Fatalf("Teste falho de propósito, não se preocupe")
// }

func TestVerificaStatusCodeDaSaudacao(t *testing.T) {
	r := SetupRotasTeste()
	r.GET("/:nome", controllers.Saudacao)
	req, _ := http.NewRequest("GET", "/matheus", nil)
	resposta := httptest.NewRecorder()
	r.ServeHTTP(resposta, req)

	if resposta.Code != http.StatusOK {
		t.Fatalf("Status ERROR: Valor recebido foi %d e o esperado era %d", resposta.Code, http.StatusOK)
	}
}
