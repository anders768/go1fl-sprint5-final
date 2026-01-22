package personaldata

import "fmt"

type Personal struct {
	// TODO: добавить поля
	Name   string  // имя
	Weight float64 // вес
	Height float64 // рост
}

func (p Personal) Print() { // выводит данные структуры на экран
	// TODO: реализовать функцию
	fmt.Println("Имя:", p.Name)
	fmt.Printf("Вес: %.2f кг.\n", p.Weight)
	fmt.Printf("Рост: %.2f м.\n", p.Height)
}
