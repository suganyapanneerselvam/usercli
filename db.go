package main

import (
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
    "log"
)

func initDB() *gorm.DB {
    dsn := "host=localhost user=postgres password=Suganya@17 dbname=usercli port=5432 sslmode=disable"
    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil {
        log.Fatal("Failed to connect database:", err)
    }

    // Auto migrate User table
    db.AutoMigrate(&User{})

    return db
}
