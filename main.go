package main

import (
	"net/http"
	"LOJA_DE_ROUPAS/loja_de_roupas"
)

func main(){
	loja_de_roupas.Rotas_cliente()
	http.ListenAndServe(":8080", nil)
}