package expense

import (
	"errors"
	"strings"
)

var (
	ErrInvalidTitle  = errors.New("некорректное название расхода")
	ErrInvalidAmount = errors.New("некорректная сумма")
	ErrNotFound      = errors.New("расход не найден")
)

type Expense struct {
	Title  string //name of expense
	Amount int64  //cost of expense
}

// ф-ция создания расхода (заполняем поля и возвращеем структуру)
func NewExpense(title string, amount int64) Expense {

	return Expense{
		Title:  title,
		Amount: amount,
	}
}

func (e Expense) Validate() error {
	if strings.TrimSpace(e.Title) == "" {
		return ErrInvalidTitle
	}
	if e.Amount <= 0 {
		return ErrInvalidAmount
	}
	return nil
}

// изменение стоимости
func (e *Expense) UpdateAmount(amount int64) error {
	if amount <= 0 {
		return ErrInvalidAmount

	}
	e.Amount = amount

	return nil

}
