package services

import (
	//"encoding/json"
	"fmt"
)

func ResolveS3Configuration(args []string) (string, error) {
	var argsLength int = len(args)

	switch (argsLength) {
		case 1:
			fmt.Print("1 argumento")
		case 2:
			fmt.Print("2 argumento")
		case 3:
			fmt.Print("3 argumento")
		default:
			fmt.Print("nenhum argumento")
	}

	return "ok", nil	
}