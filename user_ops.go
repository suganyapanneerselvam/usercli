package main

import (
    "fmt"
    "gorm.io/gorm"
    "strconv"
)

func addUser(db *gorm.DB, name, email string) {
    user := User{Name: name, Email: email}
    result := db.Create(&user)
    if result.Error != nil {
        fmt.Println("Error adding user:", result.Error)
        return
    }
    fmt.Println("User added successfully:", user.ID)
}

func listUsers(db *gorm.DB) {
    var users []User
    db.Find(&users)
    if len(users) == 0 {
        fmt.Println("No users found")
        return
    }
    for _, u := range users {
        fmt.Printf("%d: %s (%s)\n", u.ID, u.Name, u.Email)
    }
}

func updateUser(db *gorm.DB, idStr, name, email string) {
    id, _ := strconv.Atoi(idStr)
    var user User
    result := db.First(&user, id)
    if result.Error != nil {
        fmt.Println("User not found")
        return
    }

    user.Name = name
    user.Email = email
    db.Save(&user)
    fmt.Println("User updated successfully")
}

func deleteUser(db *gorm.DB, idStr string) {
    id, _ := strconv.Atoi(idStr)
    result := db.Delete(&User{}, id)
    if result.RowsAffected == 0 {
        fmt.Println("User not found")
        return
    }
    fmt.Println("User deleted successfully")
}
