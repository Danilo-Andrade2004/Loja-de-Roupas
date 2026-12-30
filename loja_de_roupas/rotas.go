package loja_de_roupas

import (
	"net/http"
)

func Rotas(){
	http.HandleFunc("/pagina-inicial", paginaInicial)
	http.HandleFunc("/cadastro", cadastroCliente)
	http.HandleFunc("/cadastrar-roupa", cadastrarRoupa)
}