package expense

import (
	"errors"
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

func TestExpenseCollection_Get(t *testing.T) {
	test := []struct {
		name     string
		expenses []Expense
		index    int
		want     Expense
		wantErr  error
	}{
		{name: "Первый расход",
			expenses: []Expense{
				{Title: "Food", Amount: 1500},
				{Title: "Transport", Amount: 500},
				{Title: "Internet", Amount: 1000},
			},
			index: 0,
			want: Expense{
				Title:  "Food",
				Amount: 1500,
			},
			wantErr: nil,
		},
		{name: "Последний расход",

			expenses: []Expense{
				{Title: "Food", Amount: 1500},
				{Title: "Transport", Amount: 500},
				{Title: "Internet", Amount: 1000},
			},
			index: 2,
			want: Expense{
				Title:  "Internet",
				Amount: 1000,
			},
			wantErr: nil,
		},
		{name: "Отрицательный индекс",

			expenses: []Expense{
				{Title: "Food", Amount: 1500},
				{Title: "Transport", Amount: 500},
				{Title: "Internet", Amount: 1000},
			},
			index:   -1,
			want:    Expense{},
			wantErr: ErrNotFound,
		},
		{name: "Индекс равен длине",

			expenses: []Expense{
				{Title: "Food", Amount: 1500},
				{Title: "Transport", Amount: 500},
				{Title: "Internet", Amount: 1000},
			},
			index:   3,
			want:    Expense{},
			wantErr: ErrNotFound,
		},
		{name: "Пустая коллекция",
			expenses: []Expense{},

			index:   0,
			want:    Expense{},
			wantErr: ErrNotFound,
		},
	}
	for _, tt := range test {
		t.Run(tt.name, func(t *testing.T) {
			collection := NewExpenseCollection()

			for _, expense := range tt.expenses {
				collection.Add(expense)
			}
			got, err := collection.Get(tt.index)

			if tt.wantErr == nil {

				if err != nil {
					t.Errorf("Ожидали %v получили %v", nil, err)
				}
				if got != tt.want {
					t.Errorf("Ожидали %v, получили %v", tt.want, got)
				}
			} else {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("Ожидали %v получили %v", tt.wantErr, err)
				}

			}

		})
	}
}
