package expense

import (
	"testing"
)

func TestNewExpense(t *testing.T) {
	title := "Food"
	amount := int64(2550)
	got := NewExpense(title, amount)

	want := Expense{
		Title:  title,
		Amount: amount,
	}
	if want != got {
		t.Fatalf("получили %v, ожидали %v", got, want)
	}
}

func TestIsValid(t *testing.T) {
	tests := []struct {
		name      string
		expense   Expense
		wantValid bool
	}{
		{
			name: "Все заполнено корректно",
			expense: Expense{
				Title:  "Food",
				Amount: 150,
			},
			wantValid: true,
		},

		{
			name: "Ошибка: Название не может быть пустым",
			expense: Expense{
				Title:  "",
				Amount: 150,
			},
			wantValid: false,
		},
		{
			name: "Ошибка: Стоимость не может быть отрицательной",
			expense: Expense{
				Title:  "Food",
				Amount: -50,
			},
			wantValid: false,
		},
		{
			name: "Ошибка: Стоимость не может быть = 0",
			expense: Expense{
				Title:  "Food",
				Amount: 0,
			},
			wantValid: false,
		},
		{
			name: "Название из пробелов",
			expense: Expense{
				Title:  "   ",
				Amount: 100,
			},
			wantValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.expense.IsValid()

			if got != tt.wantValid {
				t.Errorf("ожидали: %v, получили: %v ", tt.wantValid, got)
			}

		})
	}
}

func TestUpdateAmount(t *testing.T) {
	tests := []struct {
		name       string
		expense    Expense
		amount     int64
		wantErr    bool
		wantAmount int64
	}{
		{
			name: "Корректное изменение суммы",
			expense: Expense{
				Title:  "Food",
				Amount: 100,
			},
			amount:     150,
			wantErr:    false,
			wantAmount: 150,
		},
		{
			name: "Отрицательная сумма",
			expense: Expense{
				Title:  "Food",
				Amount: 100,
			},
			amount:     -50,
			wantErr:    true,
			wantAmount: 100,
		},
		{
			name: "Нулевая сумма",
			expense: Expense{
				Title:  "Food",
				Amount: 100,
			},
			amount:     0,
			wantErr:    true,
			wantAmount: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.expense
			err := got.UpdateAmount(tt.amount)

			if (err != nil) != tt.wantErr {
				t.Errorf("ожидали ошибку: %v, получили ошибку: %v", tt.wantErr, err)
			}
			if got.Amount != tt.wantAmount {
				t.Errorf("ожидали сумму %d, получили %d", tt.wantAmount, got.Amount)
			}
		})
	}

}
