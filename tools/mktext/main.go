// mktext vuelca las frases de fábrica del juego a assets/text/*.json (editables por el usuario).
//
//	go run ./tools/mktext [carpeta]      (desde la raíz del repo; por defecto assets/text)
//
// Hay que volver a ejecutarlo cada vez que cambie una frase en el código (TestTextFilesMatchBuiltins avisa).
package main

import (
	"fmt"
	"os"

	"partyhardy/game"
)

func main() {
	dir := "assets/text"
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	if err := game.ExportTexts(dir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("textos escritos en", dir)
}
