package database

import "fmt"

type Postqres struct{}

func (p *Postqres) Connect() {
	fmt.Println("Connected to Postqres")
}
