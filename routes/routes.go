package routes

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/zdein/gin-api-go/controllers"
)

func HandleRequests() {
	router := gin.Default()

	if router == nil {
		log.Panic("Erro ao iniciar o servidor")
		os.Exit(1)
	}

	log.Println("Servidor rodando na porta 8080")
	router.GET("/pessoas", controllers.ExibePessoas)
	router.GET("/pessoas/:id", controllers.ExibePessoaEspecificaPorID)
	router.GET("/pessoas/cpf/:cpf", controllers.BuscaPessoaPorCpf)
	router.POST("/pessoas", controllers.CriaNovaPessoa)
	router.PUT("/pessoas/:id", controllers.AtualizaPessoaEspecificaPorId)
	router.DELETE("/pessoas/:id", controllers.ApagaPessoaEspecificaPorId)

	router.Run()
}
