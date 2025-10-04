package main

import (
	"Assignment4/database"
	"Assignment4/manager"
)

func main() {
	mysqlManager := &manager.DatabaseManager{DB: &database.Mysql{}}
	mysqlManager.SaveData("MySql data")

	postgresManager := &manager.DatabaseManager{DB: &database.Postqres{}}
	postgresManager.SaveData("Postgres data")
}
