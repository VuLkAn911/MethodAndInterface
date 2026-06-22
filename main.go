package main

import (
	"fmt"
	"strings"
)


//sub 4

type TextAnalyzer struct {
	Text string
}

//sub 3

type BankAccount struct {
	Owner   string
	Balance float64
}

// sub 2
type Student struct {
	Name   string
	Grades []int
}

// sub1
type Rectangle struct {
	Width  float64
	Height float64
}

// sub1
type Shape interface {
	Area() float64
	Perimeter() float64
}

// sub2
type Person interface {
	Average() float64
	getName() string
}

// sub3
type Account interface {
	Deposit(amount float64)
	Withdraw(amount float64)
}

// sub4
type Analyzer interface {
	CountWords() int
	CountSentences() int
	CountVowels() int
}

// sub4
func (t TextAnalyzer) CountWords() int {
	return strings.Count(t.Text, " ") + 1
}

// sub4
func (t TextAnalyzer) CountSentences() int {
	summ := 0
	for _, v := range ".!?" {
		summ += strings.Count(strings.ToLower(t.Text), string(v))
	}
	return summ
}

// sub4
func (t TextAnalyzer) CountVowels() int {
	summ := 0
	for _, v := range "aeiouy" {
		summ += strings.Count(strings.ToLower(t.Text), string(v))
	}
	return summ
}

// sub3
func (b *BankAccount) Deposit(amount float64) {
	if amount <= 0 {
		fmt.Println("Сумма должна быть выше 0")
	} else {
		b.Balance += amount
	}

}

// sub3
func (b *BankAccount) Withdraw(amount float64) {
	if amount >= b.Balance {
		fmt.Println("Нет столько денег")
	} else {
		b.Balance -= amount
	}
}

// sub2
func (g Student) getName() string {
	return g.Name
}

// sub2
func (g Student) Average() float64 {
	summ := 0
	for _, v := range g.Grades {
		summ += v

	}
	return float64(summ) / float64(len(g.Grades))
}

// sub1
func (r Rectangle) Area() float64 {
	return (r.Height * r.Width)
}

// sub1
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Height + r.Width)
}

func main() {

	R := Rectangle{Width: 33.1, Height: 44.1}

	R2 := Rectangle{Width: 11.3, Height: 55.1}

	Shapes := []Shape{R, R2}

	for i, v := range Shapes {

		fmt.Printf("Прямоугольник %d: Площадь %f, Периметер %f\n", i+1, v.Area(), v.Perimeter())
	}
	fmt.Println()

	St1 := Student{Name: "Erik", Grades: []int{4, 5, 7}}
	St2 := Student{Name: "Frank", Grades: []int{6, 5, 3}}
	St3 := Student{Name: "Kirk", Grades: []int{6, 7, 8}}

	Students := []Person{St1, St2, St3}

	for _, v := range Students {
		fmt.Printf("Студент %s Cредний бал %f\n", v.getName(), v.Average())
	}

	b := BankAccount{Owner: "AAA", Balance: 333.1}
	b2 := BankAccount{Owner: "DDD", Balance: 3321.1}

	b2.Withdraw(55)
	b.Withdraw(100)

	b.Deposit(1000)
	b2.Deposit(123123)
	fmt.Printf("Счёт: %s  Баланс:%f\n", b.Owner, b.Balance)
	fmt.Printf("Счёт: %s  Баланс:%f\n", b2.Owner, b2.Balance)

	analyzer := TextAnalyzer{Text: "asdasdasda sdas dasd asd as"}

	var BB Analyzer = analyzer

	fmt.Printf("Слов: %d, предложений: %d, гласных: %d", BB.CountWords(), BB.CountSentences(), BB.CountVowels())

}
