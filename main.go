package main

import (
	"net/http"
	"LOJA_DE_ROUPAS/loja_de_roupas"
)

func main(){
	loja_de_roupas.CriarBanco()
	loja_de_roupas.Rotas()
	http.ListenAndServe(":8080", nil)
}