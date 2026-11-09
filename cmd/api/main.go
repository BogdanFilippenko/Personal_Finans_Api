package main
import ("fmt"
"github.com/BogdanFilippenko/Personal_Finans_Api/internal/expense"
)
func main(){
	fmt.Println("Personal_Finans_Api started")
	title :="Food"
	amount := int64(150)
	expenseItem := expense.NewExpense(title, amount)
	fmt.Println(expenseItem)
}