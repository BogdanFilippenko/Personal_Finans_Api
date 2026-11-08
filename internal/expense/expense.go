package expense

import (
	"errors"
	"strings"
)

type Expense struct {
	Title  string  //название расхода
	Amount float64 //стоимость
}

// ф-ция создания расхода (заполняем поля и возвращеем структуру)
func NewExpense(title string, amount float64) Expense {

	return Expense{
		Title:  title,
		Amount: amount,
	}
}

// проверка корректного ввода
func (e Expense) IsValid() bool {
	if strings.TrimSpace(e.Title) == "" {
		return false
	}
	if e.Amount <= 0 {
		return false
	}
	return true
}

// изменение стоимости
func (e *Expense) UpdateAmount(amount float64) error {
	if amount <= 0 {
		return errors.New("Сумма должна быть > 0")

	}
	e.Amount = amount

	return nil

}
