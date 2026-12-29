package loja_de_roupas

import (
	"fmt"
	"net/http"
)

var nome string

func RotasVendedor(){
	
}

func cadastroVendedor(w http.ResponseWriter, r *http.Request){
	fmt.Fprint(w, `
		<!DOCTYPE html>
		<html lang="pt-br">
			<head>
			    <meta charset="UTF-8">
			    <meta name="viewport" content="width=device-width, initial-scale=1.0">
			    <title>Loja de Roupas</title>
			</head>
			<body>

			</body>
		</html>
	`)
}