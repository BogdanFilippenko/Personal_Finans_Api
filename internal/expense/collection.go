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
