package expense

import (
	"errors"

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

func TestUpdateAmount(t *testing.T) {
	tests := []struct {
		name       string
		expense    Expense
		amount     int64
		wantErr    error
		wantAmount int64
	}{
		{
			name: "Корректное изменение суммы",
			expense: Expense{
				Title:  "Food",
				Amount: 100,
			},
			amount:     150,
			wantErr:    nil,
			wantAmount: 150,
		},
		{
			name: "Отрицательная сумма",
			expense: Expense{
				Title:  "Food",
				Amount: 100,
			},
			amount:     -50,
			wantErr:    ErrInvalidAmount,
			wantAmount: 100,
		},
		{
			name: "Нулевая сумма",
			expense: Expense{
				Title:  "Food",
				Amount: 100,
			},
			amount:     0,
			wantErr:    ErrInvalidAmount,
			wantAmount: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.expense
			err := got.UpdateAmount(tt.amount)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("ожидали ошибку: %v, получили ошибку: %v", tt.wantErr, err)
			}
			if got.Amount != tt.wantAmount {
				t.Errorf("ожидали сумму %d, получили %d", tt.wantAmount, got.Amount)
			}
		})
	}

}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		expense Expense
		wantErr error
	}{
		{
			name: "Корректный расход",
			expense: Expense{
				Title:  "food",
				Amount: 100,
			},
			wantErr: nil,
		},
		{
			name: "Пустое название",
			expense: Expense{
				Title:  "",
				Amount: 100,
			},
			wantErr: ErrInvalidTitle,
		},
		{
			name: "Название из пробелов",
			expense: Expense{
				Title:  "    ",
				Amount: 100,
			},
			wantErr: ErrInvalidTitle,
		},
		{
			name: "Отрицательная сумма",
			expense: Expense{
				Title:  "food",
				Amount: -100,
			},
			wantErr: ErrInvalidAmount,
		},
		{
			name: "Нулевая сумма",
			expense: Expense{
				Title:  "food",
				Amount: 0,
			},
			wantErr: ErrInvalidAmount,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.expense.Validate()
			if tt.wantErr == nil {
				if err != nil {
					t.Errorf("Не ожидали ошибки, а получили: %v", err)
				}
			} else {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("Ожидали ошибку %v, получили: %v", tt.wantErr, err)
				}
			}

		})
	}
}
