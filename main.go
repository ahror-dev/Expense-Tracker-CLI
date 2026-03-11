package main

import (
	"encoding/json"
	"flag"
	"time"
	"fmt"
	"os"
)


//  harajatlar uchun struct

type Expense struct {
	ID int `json:"id"`
	Date time.Time `json:"date"`
	Description string `json:"description"`
	Amount float64 `json:"amount"`
}



// fayl yaratamiz
const dbFile = "expenses.json"

// Malumotlarni oqish
func readDB() ([]Expense, error) {
	file, err := os.ReadFile(dbFile)
	// Error
	if err != nil {
		if os.IsNotExist(err) {
			return []Expense{}, nil}
		
		return nil, err

	}

	var expenses []Expense

	err = json.Unmarshal(file, &expenses)
	return expenses, err



}

// malumotlarni saqlash
func writeDB(expenses []Expense) error {
	data, err := json.MarshalIndent(expenses, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(dbFile, data, 0644)

}


// asosiy funksiya
func main() {
	if len(os.Args) <2 {
		printUsage()
		return
	}

	command := os.Args[1]


	switch command {
	case "add":
		addCmd := flag.NewFlagSet("add", flag.ExitOnError)
		desc := addCmd.String("desc", "", "Harajat haqida malumot")
		amount := addCmd.Float64("amount", 0, "Harajat miqdori")
		addCmd.Parse(os.Args[2:])

		if *desc == "" || *amount <= 0 {
			fmt.Println("Harajat tavsifi va miqdorini kiring!")
			return
		}

		expenses, _ := readDB()
		id := 1


		if len(expenses) > 0 {
			id = expenses[len(expenses)-1].ID + 1

		}

		newExp := Expense{
			ID: id,
			Date: time.Now(),
			Description: *desc,
			Amount: *amount,
		}

		expenses = append(expenses, newExp)
		writeDB(expenses)
		fmt.Printf("Yangi harajat qoshildi: %s - %.2f\n, [ID: %d]", newExp.Description, newExp.Amount, id)



	case "list":
		expenses, _ := readDB() 
		fmt.Printf("%-5s %-20s %-30s %10s\n", "ID", "Sana", "Tavsif", "Miqdor")
for _, e := range expenses {
	fmt.Printf("%-5d %-20s %-30s $%10.2f\n", e.ID, e.Date.Format("02.01.2006-15:04:05"), e.Description, e.Amount)
}

	case "summary":
		sumCmd := flag.NewFlagSet("summary", flag.ExitOnError)
		month := sumCmd.Int("month", 0, "filter by month(1-12)")
		sumCmd.Parse(os.Args[2:])

		expenses, _ := readDB()
		var total float64
		currentYear := time.Now().Year()

		if *month > 0 {
			for _, e := range expenses {
				if int(e.Date.Month()) == *month && e.Date.Year() == currentYear {
					total += e.Amount 
				}
			}
			monthName := time.Month(*month).String()
			fmt.Printf("%s'dagi jami harajatlar: $%.2f \n", monthName, total)

		}else {
			for _, e := range expenses {
				total += e.Amount

			}
			fmt.Printf("Jami harajatlar: %.2f \n", total)
		}
	
	case "delete":
		delCmd := flag.NewFlagSet("delete", flag.ExitOnError)
		id := delCmd.Int("id", 0, "O`chiriladigan harajat id'si")
		delCmd.Parse(os.Args[2:])

		expenses, _ := readDB()
		var newExpenses []Expense
		found := false


		for _, e := range expenses {
			if e.ID != *id {
				newExpenses = append(newExpenses, e)

			}else {
				found = true
			}
		}
		if found {
			writeDB(newExpenses)
			fmt.Println("Harajat ochirildi!")
		}else {
			fmt.Println("Xato: Harajat ID'si topilmadi!")
		}
	
	default:
		printUsage()
	}
}

func printUsage() {
	fmt.Println("Usage: expense-tracker <command> [options]")
	fmt.Println("Commands: add, list, summary, delete")
}
