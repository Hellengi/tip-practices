package main

import (
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	for _, cost := range []int{10, 11, 12, 13, 14} {
		start := time.Now()
		for i := 0; i < 5; i++ {
			_, _ = bcrypt.GenerateFromPassword([]byte("Secret123!"), cost)
		}
		fmt.Printf("cost=%d  %v\n", cost, (time.Since(start) / 5).Round(time.Millisecond))
	}
}
