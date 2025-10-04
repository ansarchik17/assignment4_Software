package manager

import (
	"Assignment4/database"
	"fmt"
)

type DatabaseManager struct {
	DB database.Database
}

func (databaseManager *DatabaseManager) SaveData(data string) {
	databaseManager.DB.Connect()
	fmt.Println("Saving data: " + data)
}
