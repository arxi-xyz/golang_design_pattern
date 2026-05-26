package database_instance

import "math/rand"

type Database struct {
	Database string
	id       int
}

var instance *Database

func GetInstance() *Database {
	if instance == nil {
		instance = &Database{
			Database: "mysql",
			id:       rand.Int(),
		}
	}
	return instance
}
