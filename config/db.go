package config

import (
    "log"
	"gorm.io/driver/postgres"
	" gorm.io/gorm"
)
var DB*gorm.DB
func ConnectDB(){
	dsn:="host-localhost user=postgres password=1234 dbname=ecommerce port=5432 sslmode=disable"

	db,err:=gorm.Open(postgres.Open(dsn),&gorm.Config{})
	if err !=nil{
		log.Fatal("Database connection failed:",err)
	}
	sqlDB,_:= db.DB()
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)
	DB = db
}