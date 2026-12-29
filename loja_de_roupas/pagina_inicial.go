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
					.botaocadastro {
						padding: 15px;
						background-color: black;
						text-align: center;
						font-family: sans-serif;
					}

					h3 {
						text-align: center;
					}

					button {
						border: 0px;
						background-color: #FFD700;
					}
				</style>
			</head>
			<body>
				<h3>cadastre-se:</h3>
				<br>
				<div class="botaocadastro">
					<a href="/cadastro">
						<button type="submit">Cadastro</button>
					</a>
				</div>
			</body>
		</html>`)
}