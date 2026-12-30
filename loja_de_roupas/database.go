package loja_de_roupas

import (
	_ "modernc.org/sqlite"
	"database/sql"
)

var banco *sql.DB

func CriarBanco(){
	banco, _ = sql.Open("sqlite", "loja_de_roupas.db")

    banco.Exec(`
        CREATE TABLE IF NOT EXISTS cliente (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            nome TEXT,
			email TEXT UNIQUE,
			dataNascimento DATE
        )
    `)

	banco.Exec(`
		CREATE TABLE IF NOT EXISTS vendedor(
            nome TEXT,
			email TEXT UNIQUE
		)
	`)

	banco.Exec(`
		INSERT OR IGNORE INTO vendedor (nome, email)
		VALUES ('vendedor', 'vendedor123@gmail.com');
	`)
}