package main

import (
    "fmt"
    "os"
)

func main() {
    if len(os.Args) < 2 {
        fmt.Println("Usage: usercli [add|list|update|delete]")
        return
    }

    db := initDB()

    command := os.Args[1]

    switch command {
    case "add":
        if len(os.Args) < 4 {
            fmt.Println("Usage: usercli add <name> <email>")
            return
        }
        name := os.Args[2]
        email := os.Args[3]
        addUser(db, name, email)

    case "list":
        listUsers(db)

    case "update":
        if len(os.Args) < 5 {
            fmt.Println("Usage: usercli update <id> <newname> <newemail>")
            return
        }
        updateUser(db, os.Args[2], os.Args[3], os.Args[4])

    case "delete":
        if len(os.Args) < 3 {
            fmt.Println("Usage: usercli delete <id>")
            return
        }
        deleteUser(db, os.Args[2])

    default:
        fmt.Println("Unknown command:", command)
    }
}
