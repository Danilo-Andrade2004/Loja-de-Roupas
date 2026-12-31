package loja_de_roupas

import (
	"fmt"
	"net/http"
)

func cadastrarRoupa(w http.ResponseWriter, r *http.Request){
	preco = r.FormValue("preco")
	categoria = r.FormValue("categoria")
	foto = r.FormValue("foto")

	if vendedorLogado == false {
        fmt.Fprint(w, "Acesso permitido somente ao vendedor!")
        return
    }

	if r.Method == "POST"{
		fmt.Fprintf(w, `
			<html>
				<body>
					<h2>Roupa registrada no sistema!</h2>
				</body>
			</html>
		`)
		
		return
	}

	fmt.Fprintf(w, `
		<!DOCTYPE html>
		<html lang="pt-br">
			<head>
			    <meta charset="UTF-8">
			    <meta name="viewport" content="width=device-width, initial-scale=1.0">
			    <title>Loja de Roupas</title>
			</head>
			<body>
				<h3>Cadastre a roupa para a venda:</h3>
				
				<div class="formulario-roupa">
					<form action="/cadastrar-roupa" method="POST">
						<label for="preco" name="preco">Preço:</label>
						<input type="number" step="0.01" id="preco" placeholder="Informe o preço:">
						<label for="categoria" name="categoria">Categoria:</label>
						<input type="text" id="categoria" placeholder="Informe a categoria:">
						<br>
						<label name="foto">Foto:</label>
						<input type="file" name="foto" accept="image/*" onchange="mostrar(this, 'foto')">
						<img id="foto" width="200">

						<script>
    						function mostrar(arquivo, id) {
        						let elemento = document.getElementById(id);
        						let arquivoSelecionado = arquivo.files[0];
								elemento.src = URL.createObjectURL(arquivoSelecionado);
							}
						</script>
						<br>
						<button type="submit">Enviar Dados</button>
					</form>
				</div>
			</body>
		</html>
	`)
}