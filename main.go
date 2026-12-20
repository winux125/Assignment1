package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/winux125/Assignment1/Bank"
	"github.com/winux125/Assignment1/Company"
	"github.com/winux125/Assignment1/Library"
	"github.com/winux125/Assignment1/Shapes"
)

var scanner = bufio.NewScanner(os.Stdin)

func read(prompt string) string {
	for {
		fmt.Print(prompt)
		if !scanner.Scan() {
			os.Exit(0)
		}
		value := strings.TrimSpace(scanner.Text())
		if value != "" {
			return value
		}
		fmt.Println("Please enter a value.")
	}
}

func number(prompt string) float64 {
	for {
		n, err := strconv.ParseFloat(read(prompt), 64)
		if err == nil && n > 0 && !math.IsInf(n, 1) {
			return n
		}
		fmt.Println("Enter a positive number.")
	}
}

func clearScreen() {
	fmt.Print("\033[2J\033[H")
}

func main() {
	lib := library.InitializeLibrary()
	var staff company.Company
	var account bank.BankAccount
	var collection []shapes.Shape

	for {
		clearScreen()
		fmt.Println("===== ASSIGNMENT 1 =====")
		fmt.Println("1. Library Management System")
		fmt.Println("2. Shapes & Interfaces")
		fmt.Println("3. Employee Management System")
		fmt.Println("4. Bank Account Simulation")
		fmt.Println("0. Exit")
		switch read("Enter your choice: ") {
		case "1":
			libraryMenu(lib)
		case "2":
			collection = shapesMenu(collection)
		case "3":
			companyMenu(&staff)
		case "4":
			bankMenu(&account)
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice. Press Enter to try again.")
			scanner.Scan()
		}
	}
}

func libraryMenu(lib *library.Library) {
	clearScreen()
	for {
		fmt.Println("\n===== LIBRARY MENU =====")
		fmt.Println("1. Add Book")
		fmt.Println("2. Borrow Book")
		fmt.Println("3. Return Book")
		fmt.Println("4. List Available Books")
		fmt.Println("0. Back to Main Menu")

		switch read("Enter your choice: ") {
		case "1":
			book := library.Book{
				ID:     strconv.Itoa(len(lib.Books) + 1),
				Title:  read("Title: "),
				Author: read("Author: "),
			}
			err := lib.AddBook(book)
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Book added. ID:", book.ID)
			}
		case "2":
			err := lib.BorrowBook(read("Book ID: "))
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Book borrowed.")
			}
		case "3":
			err := lib.ReturnBook(read("Book ID: "))
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Book returned.")
			}
		case "4":
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
			}
			for _, book := range books {
				fmt.Printf("ID %s | %s by %s\n", book.ID, book.Title, book.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func printShape(s shapes.Shape) {
	fmt.Printf("%T | Area %.2f | Perimeter %.2f\n", s, s.Area(), s.Perimeter())
}

func shapesMenu(collection []shapes.Shape) []shapes.Shape {
	clearScreen()
	for {
		fmt.Println("\n===== SHAPES MENU =====")
		fmt.Println("1. Rectangle")
		fmt.Println("2. Circle")
		fmt.Println("3. Square")
		fmt.Println("4. Triangle")
		fmt.Println("5. Show All Shapes")
		fmt.Println("0. Back to Main Menu")

		var shape shapes.Shape
		switch read("Enter your choice: ") {
		case "1":
			shape = shapes.Rectangle{Width: number("Width: "), Height: number("Height: ")}
		case "2":
			shape = shapes.Circle{Radius: number("Radius: ")}
		case "3":
			shape = shapes.Square{Side: number("Side: ")}
		case "4":
			t := shapes.Triangle{A: number("Side A: "), B: number("Side B: "), C: number("Side C: ")}
			if !t.Valid() {
				fmt.Println("These sides cannot form a triangle.")
				continue
			}
			shape = t
		case "5":
			if len(collection) == 0 {
				fmt.Println("No shapes yet.")
			}
			for _, s := range collection {
				printShape(s)
			}
			continue
		case "0":
			return collection
		default:
			fmt.Println("Invalid choice.")
			continue
		}
		collection = append(collection, shape)
		printShape(shape)
	}
}

func companyMenu(staff *company.Company) {
	clearScreen()
	for {
		fmt.Println("\n===== COMPANY MENU =====")
		fmt.Println("1. Add Full-Time Employee")
		fmt.Println("2. Add Part-Time Employee")
		fmt.Println("3. List Employees")
		fmt.Println("0. Back to Main Menu")

		choice := read("Enter your choice: ")
		switch choice {
		case "1", "2":
			id, err := strconv.ParseUint(read("Employee ID: "), 10, 64)
			if err != nil || id == 0 {
				fmt.Println("Enter a positive integer ID.")
				continue
			}
			name := read("Name: ")
			var employee company.Employee
			if choice == "1" {
				employee = company.FullTimeEmployee{Name: name, MonthlySalary: number("Monthly salary: ")}
			} else {
				employee = company.PartTimeEmployee{Name: name, HourlyRate: number("Hourly rate: "), HoursWorked: number("Hours worked: ")}
			}
			err = staff.AddEmployee(id, employee)
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Employee added.")
			}
		case "3":
			employees := staff.ListEmployees()
			if len(employees) == 0 {
				fmt.Println("No employees yet.")
			}
			for _, details := range employees {
				fmt.Println(details)
			}
		case "0":
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func readAmount() int64 {
	for {
		whole, fraction, _ := strings.Cut(read("Amount: "), ".")
		if len(fraction) <= 2 && (whole != "" || fraction != "") {
			digits := whole + (fraction + "00")[:2]
			cents, err := strconv.ParseInt(digits, 10, 64)
			if err == nil && cents > 0 {
				return cents
			}
		}
		fmt.Println("Enter a positive amount like 12.50.")
	}
}

func money(cents int64) string {
	return fmt.Sprintf("%d.%02d", cents/100, cents%100)
}

func bankMenu(account *bank.BankAccount) {
	clearScreen()
	for {
		fmt.Println("\n===== BANK MENU =====")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Check Balance")
		fmt.Println("4. Transaction History")
		fmt.Println("0. Back to Main Menu")

		choice := read("Enter your choice: ")
		switch choice {
		case "1", "2":
			amount := readAmount()
			var err error
			if choice == "1" {
				err = account.Deposit(amount)
			} else {
				err = account.Withdraw(amount)
			}
			if err != nil {
				fmt.Println(err)
			}
			fmt.Println("Balance:", money(account.GetBalance()))
		case "3":
			fmt.Println("Balance:", money(account.GetBalance()))
		case "4":
			if len(account.Transactions) == 0 {
				fmt.Println("No transactions yet.")
			}
			for i, t := range account.Transactions {
				fmt.Printf("%d. %s %s\n", i+1, t.Kind, money(t.Amount))
			}
		case "0":
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}
