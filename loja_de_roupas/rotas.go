package loja_de_roupas

import (
	"net/http"
)

func Rotas(){
	http.HandleFunc("/pagina-inicial", paginaInicial)
	http.HandleFunc("/cadastro", cadastro)
	http.HandleFunc("/cadastrar-roupa", cadastrarRoupa)
	http.HandleFunc("/entrar-vendedor", loginVendedor)
}