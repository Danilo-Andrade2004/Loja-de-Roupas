package loja_de_roupas

import (
	"fmt"
	"net/http"
)

var nome string
var email string
var data_nascimento string

func Rotas_cliente(){
	http.HandleFunc("/cadastro", cadastro_cliente)
}

func cadastro_cliente(w http.ResponseWriter, r *http.Request){

	nome = r.FormValue("nome")
	email = r.FormValue("email")
	data_nascimento = r.FormValue("data_nascimento")

	if r.Method == "POST"{
		fmt.Fprintf(w,`
			<html>
				<body>
					<p>Olá, %s!<p>
				</body>
			</html>
		`, nome)
		return
	}

	fmt.Fprint(w, `
		<!DOCTYPE html>
		<html lang="pt-br">
			<head>
			    <meta charset="UTF-8">
			    <meta name="viewport" content="width=device-width, initial-scale=1.0">
			    <title>Loja de Roupas</title>

				<style>
					.formulario {
						background-color: #FFD700;
						padding: 15px;
						font-family: sans-serif;
					}
				</style>
			</head>
			<body>
				<h3>Insira os seus dados:</h3>

				<div class="formulario">
					<form action="/cadastro" method="POST">
						<label for="nome" name="nome">Nome:</label>
						<input type="text" id="nome" name="nome" placeholder="Insira o seu nome">

						<label for="email" name="email">Email:</label>
						<input type="text" id="email" name="email" placeholder="Insira o seu email">

						<label for="data_nascimento" name="data-nascimento">Data de Nascimento:</label>
						<input type="date" id="data_nascimento" name="data_nascimento">

						<button type="submit">Enviar</button>
					</form>
				</div class="formulario">
			</body>
		</html>
	`)
}