package main

import (
    "fmt"
    "unicode/utf8"
)

func main() {
    s := "Go ভাষা 😊"

    fmt.Println("Total bytes:", len(s))
    fmt.Println("Total runes:", utf8.RuneCountInString(s))
    fmt.Println()

    for i, r := range s {
        // rune কে byte slice এ convert করে length বের করবো
        runeBytes := []byte(string(r))
        fmt.Printf("Index %d | Rune: %c | CodePoint: U+%04X | Bytes: %d\n",
            i, r, r, len(runeBytes))
    }
}
