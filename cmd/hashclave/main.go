// Comando hashclave genera el hash bcrypt de una contraseña.
//
// Uso:
//
//	go run ./cmd/hashclave "MiClaveSegura123"
//
// Sirve para sembrar el primer usuario administrador directamente en SQL,
// cuando todavía no hay ningún ADMINISTRADOR que pueda usar POST /usuarios.
package main

import (
	"fmt"
	"os"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, `uso: go run ./cmd/hashclave "contrasena"`)
		os.Exit(1)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(os.Args[1]), 12)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error generando el hash: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(string(hash))
}
