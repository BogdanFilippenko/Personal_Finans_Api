package expense

type ExpenseCollection struct {
	expenses []Expense
}

func NewExpenseCollection() ExpenseCollection {
	return ExpenseCollection{
		expenses: make([]Expense, 0),
	}
}

func (c *ExpenseCollection) Add(expense Expense) {

	c.expenses = append(c.expenses, expense)
}

func (c ExpenseCollection) Get(index int) (Expense, error) {

	if index < 0 {
		return Expense{}, ErrNotFound
	} else if index >= len(c.expenses) {
		return Expense{}, ErrNotFound
	}

	return c.expenses[index], nil

}
