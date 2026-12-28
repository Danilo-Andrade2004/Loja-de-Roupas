package main

import (
	"net/http"
	"LOJA_DE_ROUPAS/loja_de_roupas"
)

func main(){
	loja_de_roupas.RotasCliente()
	loja_de_roupas.RotasPaginaInicial()
	http.ListenAndServe(":8080", nil)
}