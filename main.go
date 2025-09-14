package main

import (
    "fmt"
    "net"
)

func main() {
    interfaces, err := net.Interfaces()
    if err != nil {
        fmt.Println("Помилка при отриманні інтерфейсів:", err)
        return
    }

    for _, i := range interfaces {
        fmt.Println("Інтерфейс:", i.Name)
        addrs, err := i.Addrs()
        if err != nil {
            fmt.Println("Помилка при отриманні адрес:", err)
            continue
        }
        for _, addr := range addrs {
            fmt.Println("  IP-адреса:", addr.String())
        }
    }
}
