package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/MatheusVictorMartins/goStudentsRestAPI/controllers"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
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
	assert.Equal(t, http.StatusOK, resposta.Code, "Os códigos comparados deveriam ser iguais")
	mockResposta := `{"API diz:":"E ai matheus, tudo beleza?"}`
	respostaBody, _ := io.ReadAll(resposta.Body)
	assert.Equal(t, mockResposta, string(respostaBody))
}
