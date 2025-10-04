package database

import "fmt"

type Mysql struct{}

func (m *Mysql) Connect() {
	fmt.Println("Connected to mysql")
}
