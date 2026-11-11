package expense

import (
	"testing"
)

func TestNewExpenseCollection(t *testing.T) {
	testExpenses := NewExpenseCollection()

	if len(testExpenses.expenses) != 0 {
		t.Errorf("Ожидали %d получили %d", 0, len(testExpenses.expenses))
	}
	if testExpenses.expenses == nil {
		t.Errorf("Ошибка: слайс равен 0")
	}

}

func TestExpenseCollection_Add(t *testing.T) {
	collection := NewExpenseCollection()
	expense := Expense{
		Title:  "Food",
		Amount: 1500,
	}
	collection.Add(expense)
	if len(collection.expenses) != 1 {
		t.Errorf("Ожидали %v получили %v", 1, len(collection.expenses))
	}

	if collection.expenses[0].Amount != 1500 {
		t.Errorf("Ожидали %v получили %v", 1500, collection.expenses[0].Amount)
	}
	if collection.expenses[0].Title != "Food" {
		t.Errorf("Ожидали %v получили %v", "Food", collection.expenses[0].Title)
	}

}
