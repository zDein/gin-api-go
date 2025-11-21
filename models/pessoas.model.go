package models

import "time"

type Pessoa struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Nome     string `json:"nome"`
	CPF      string `json:"cpf" gorm:"uniqueIndex"`
	Telefone string `json:"telefone"`
}

var Pessoas []Pessoa
