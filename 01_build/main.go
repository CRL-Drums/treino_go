package main

import "fmt"

func main() {
	fmt.Println("iai meu chapa!")
	iteracao()

	// Declaração curta com inferência de tipo
	msg := "primeira"
	fmt.Println("msg:", msg)

	// Reatribuição (sem dois-pontos)
	msg = "segunda"
	fmt.Println("msg:", msg)

	// Múltiplas variáveis e swap
	x, y := 10, 20
	fmt.Println("x,y:", x, y)
	x, y = y, x
	fmt.Println("swap x,y:", x, y)

	// Mapa e "comma ok"
	m := map[string]int{"a": 1}
	v, ok := m["a"]
	fmt.Println("m['a']:", v, "ok:", ok)

	// Declaração curta em if com escopo limitado
	if q, err := divide(10, 2); err != nil {
		fmt.Println("err:", err)
	} else {
		fmt.Println("q:", q)
	}
}

func iteracao() {
	for i := range 5 {
		fmt.Printf("Iteracao de numero %d\n", i)
	}
}

func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("divisão por zero")
	}
	return a / b, nil
}
