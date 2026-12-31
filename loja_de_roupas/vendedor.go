package loja_de_roupas

import (
	"fmt"
	"net/http"
	"database/sql"
)

func loginVendedor(w http.ResponseWriter, r *http.Request){

	nome = r.FormValue("nome")
	email = r.FormValue("email")

	if r.Method == "POST"{
		erro := banco.QueryRow("SELECT nome, email FROM vendedor WHERE nome = ? AND email = ?", nome, email).Scan(&nome, &email)

		if erro == nil{
			vendedorLogado = true
			fmt.Fprintf(w, `
				<html>
					<body>
						<h1>Olá, %s!</h1>
					</body>
				</html>
			`, nome)
		} else if erro != sql.ErrNoRows{
			fmt.Fprintf(w, `
				<html>
					<body>
						<h1>você não tem autorização para acessar essa conta, somente o vendedor!</h1>
					</body>
				</html>
			`)
		} else {
			fmt.Fprintf(w, `
				<html>
					<body>
						<h1>conta inexistente ou não tem acesso a página de vendedor!</h1>
					</body>
				</html>
			`)
		}

		return
	}

	fmt.Fprint(w, `
			<!DOCTYPE html>
			<html lang="pt-br">
				<head>
				    <meta charset="UTF-8">
				    <meta name="viewport" content="width=device-width, initial-scale=1.0">
				    <title>Loja de Roupas</title>
				</head>
				<body>
					<h3>Insira os seus dados para efetuar o login:</h3>

					<form action="/entrar-vendedor" method="POST">
						<label for="nome" name="nome">Nome:</label>
						<input type="text" id="nome" name="nome" placeholder="Informe o nome:">
						<label for="email" name="email">Email:</label>
						<input type="text" id="email" name="email" placeholder="Informe o email:">
						<button type="submit">Fazer Login</button>
					</form>
				</body>
			</html>
		`)
}