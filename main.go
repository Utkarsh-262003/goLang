package main

import "fmt"

func main() {

    age := 23
    projectName := "goLangLearning"
    fmt.Println(age, projectName)
    age = 24
    fmt.Println(age, projectName)
    var count int
    var title string
    var active bool
    fmt.Println(count, title, active)
    const pi = 3.145287
    fmt.Println(pi)
    if age >= 21 {
        fmt.Println("Can Deploy")
    } else {
        fmt.Println("Too Young")
    }

    plan := "pro"

    switch plan {
    case "free":
        fmt.Println("Basic Access")
    case "pro":
        fmt.Println("Pro Access")
    case "Enterprise":
        fmt.Println("mmm Yummy")
    default:
        fmt.Println("Pay up nigga")
    }

}