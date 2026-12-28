package loja_de_roupas

import (
	"net/http"
	"fmt"
)

func RotasPaginaInicial(){
	http.HandleFunc("/pagina-inicial", paginaInicial)
}

func paginaInicial(w http.ResponseWriter, r *http.Request){
	fmt.Fprint(w, `
		<!DOCTYPE html>
		<html lang="pt-br">
			<head>
			    <meta charset="UTF-8">
			    <meta name="viewport" content="width=device-width, initial-scale=1.0">
			    <title>Loja de Roupas</title>

				<style>
					.botão-cadastro {
						color: #FFD700;
						padding: 15px;
						font-family: sans-serif;
						font-color: black;
					}
				</style>
			</head>
			<body>
				<h3>cadastre-se:</h3>
				<br>
				<div class="botão-cadastro">
					<a href="/cadastro">
						<button type="submit">Enviar</button>
					</a>
				</div>
			</body>
		</html>`)
}