package db

import (
	"boilerplate/storage"
	_ "boilerplate/storage/db/mysql"
	_ "boilerplate/storage/db/postgres"
	_ "boilerplate/storage/db/sqlite"
)

func NewDBDriver(driver, dsn string) (storage.Driver, error) {
	return storage.Open(driver, dsn)
}
