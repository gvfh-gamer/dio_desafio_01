package main

import "fmt"

const ebulicaoH2OKelvin = 373.15
const congelamentoH2OFahrenheit = 32.0

func main() {
	fmt.Printf("A temperatura da água em ebulição em Celsius é: %g\nEnquanto em Kelvin é: %g\n ", coversao(), ebulicaoH2OKelvin)

}

func coversao() float64 {

	return ebulicaoH2OKelvin - 273.15

}
