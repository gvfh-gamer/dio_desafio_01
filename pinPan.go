package main

import (
	"fmt"
	"strconv"
	"time"
)

func main() {
	pinPan(100)
}

func pinPan(n int) {
	for i := 1; i <= n; i++ {
		time.Sleep(time.Millisecond * 300)
		saida := ""

		if i%3 == 0 {
			saida += "pin "

		}
		if i%5 == 0 {
			saida += "pan "

		}
		if i%7 == 0 {
			saida += "pun"

		}
		if saida == "" {
			saida = strconv.Itoa(i)

		}

		fmt.Println(saida)

	}
}
