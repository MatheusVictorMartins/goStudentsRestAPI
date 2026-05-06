package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/MatheusVictorMartins/goStudentsRestAPI/config"
	"github.com/MatheusVictorMartins/goStudentsRestAPI/controllers"
	"github.com/MatheusVictorMartins/goStudentsRestAPI/database"
	"github.com/MatheusVictorMartins/goStudentsRestAPI/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func SetupRotasTeste() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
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

var ID int

func CriaAlunoMock() {
	aluno := models.Aluno{Nome: "Aluno teste", RG: "123456789", CPF: "01234567890"}
	database.DB.Create(&aluno)
	ID = int(aluno.ID)
}

func DeletaAlunoMock() {
	var aluno models.Aluno
	database.DB.Delete(&aluno, ID)
}

func TestVerificaExibeAlunosHandler(t *testing.T) {
	config.LoadEnv()
	database.ConectaComBancoDeDados()
	CriaAlunoMock()
	defer DeletaAlunoMock()
	r := SetupRotasTeste()
	r.GET("/alunos", controllers.ExibeTodosAlunos)
	req, _ := http.NewRequest("GET", "/alunos", nil)
	resposta := httptest.NewRecorder()
	r.ServeHTTP(resposta, req)
	assert.Equal(t, http.StatusOK, resposta.Code)
}

func TestBuscaAlunoPorCPFHandler(t *testing.T) {
	config.LoadEnv()
	database.ConectaComBancoDeDados()
	CriaAlunoMock()
	defer DeletaAlunoMock()
	r := SetupRotasTeste()
	r.GET("/alunos/cpf/:cpf", controllers.BuscaAlunoPorCPF)
	req, _ := http.NewRequest("GET", "/alunos/cpf/01234567890", nil)
	resposta := httptest.NewRecorder()
	r.ServeHTTP(resposta, req)
	assert.Equal(t, http.StatusOK, resposta.Code)
}

func TestBuscaAlunoPorIDHandler(t *testing.T) {
	config.LoadEnv()
	database.ConectaComBancoDeDados()
	CriaAlunoMock()
	defer DeletaAlunoMock()

	r := SetupRotasTeste()
	r.GET("/alunos/:id", controllers.BuscaAlunoPorID)
	path := "/alunos/" + strconv.Itoa(ID)
	req, _ := http.NewRequest("GET", path, nil)
	resposta := httptest.NewRecorder()
	r.ServeHTTP(resposta, req)
	var alunoMock models.Aluno
	json.Unmarshal(resposta.Body.Bytes(), &alunoMock)
	fmt.Println(alunoMock.Nome)
	assert.Equal(t, "Aluno teste", alunoMock.Nome, "Os nomes estão diferentes")
	assert.Equal(t, "01234567890", alunoMock.CPF, "Os CPFs deveriam ser iguais")
	assert.Equal(t, "123456789", alunoMock.RG, "Os RGs deveriam ser iguais")
}

func TestDeletaAlunoHandler(t *testing.T) {
	config.LoadEnv()
	database.ConectaComBancoDeDados()
	CriaAlunoMock()

	r := SetupRotasTeste()
	r.DELETE("/alunos/:id", controllers.DeletaAluno)
	path := "/alunos/" + strconv.Itoa(ID)
	req, _ := http.NewRequest("DELETE", path, nil)
	resposta := httptest.NewRecorder()
	r.ServeHTTP(resposta, req)
	assert.Equal(t, http.StatusOK, resposta.Code, "Os códigos deveriam ser iguais")
}

func TestEditaUmAlunoHandler(t *testing.T) {
	config.LoadEnv()
	database.ConectaComBancoDeDados()

	CriaAlunoMock()
	defer DeletaAlunoMock()

	r := SetupRotasTeste()
	r.PATCH("/alunos/:id", controllers.EditaAluno)
	aluno := models.Aluno{Nome: "Aluno teste", RG: "473456789", CPF: "01234567870"}
	valorJson, _ := json.Marshal(aluno)
	path := "/alunos/" + strconv.Itoa(ID)
	req, _ := http.NewRequest("PATCH", path, bytes.NewBuffer(valorJson))
	resposta := httptest.NewRecorder()
	r.ServeHTTP(resposta, req)
	var alunoMockAtualizado models.Aluno
	json.Unmarshal(resposta.Body.Bytes(), &alunoMockAtualizado)
	assert.Equal(t, "01234567870", alunoMockAtualizado.CPF, "Os CPFs deveriam ser iguais")
	assert.Equal(t, "473456789", alunoMockAtualizado.RG, "Os RGs deveriam ser iguais")
	assert.Equal(t, "Aluno teste", alunoMockAtualizado.Nome, "Os Nomes deveriam ser iguais")

}
