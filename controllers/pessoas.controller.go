package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	models "github.com/zdein/gin-api-go/Models"
	"github.com/zdein/gin-api-go/db"
)

func ExibePessoas(c *gin.Context) {
	var pessoas []models.Pessoa
	db.DB.Find(&pessoas)

	if len(pessoas) == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "pessoas não encontradas ou não cadastradas",
		})
		return
	}

	c.JSON(http.StatusOK, pessoas)
}

func ExibePessoaEspecificaPorID(c *gin.Context) {
	var pessoa models.Pessoa
	id := c.Params.ByName("id")

	if err := db.DB.First(&pessoa, id).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Pessoa não encontrada",
		})
		return
	}

	c.JSON(http.StatusOK, pessoa)
}

func CriaNovaPessoa(c *gin.Context) {
	var pessoa models.Pessoa

	if err := c.ShouldBindJSON(&pessoa); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	if err := db.DB.Create(&pessoa).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao criar pessoa"})
		return
	}

	c.JSON(http.StatusCreated, pessoa)
}

func ApagaPessoaEspecificaPorId(c *gin.Context) {
	var pessoa models.Pessoa
	id := c.Param("id")

	if err := db.DB.Delete(&pessoa, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "pessoa apagada com sucesso",
	})
}

func AtualizaPessoaEspecificaPorId(c *gin.Context) {
	var novaPessoa models.Pessoa
	id := c.Param("id")

	if err := c.ShouldBindJSON(&novaPessoa); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	if err := db.DB.Model(&models.Pessoa{}).Where("id = ?", id).Updates(&novaPessoa).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "usuario atualizado com sucesso",
	})
}

func BuscaPessoaPorCpf(c *gin.Context) {
	var pessoa models.Pessoa
	cpf := c.Param("cpf")

	if err := db.DB.Where(&models.Pessoa{CPF: cpf}).First(&pessoa).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	if pessoa.ID == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "pessoa não encontrada",
		})
		return
	}

	c.JSON(http.StatusOK, pessoa)
}
