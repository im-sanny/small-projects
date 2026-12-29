package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Todo struct {
	ID   int
	Text string
	Done bool
}

type TodoStore struct {
	todos  []Todo
	nextID int
}

func NewTodoStore() *TodoStore {
	return &TodoStore{
		todos: []Todo{
			{ID: 1, Text: "write 10 lines of code", Done: false},
			{ID: 2, Text: "don't waste much time in social", Done: false},
		},
		nextID: 3,
	}
}

func (ts *TodoStore) Add(text string, done bool) {
	if strings.TrimSpace(text) == "" {
		fmt.Println("Error: todo text cannot be empty")
		return
	}
	ts.todos = append(ts.todos, Todo{
		ID:   ts.nextID,
		Text: text,
		Done: done,
	})
	ts.nextID++
	fmt.Printf("✓ Added todo #%d: %s\n", ts.nextID-1, text)
}

func (ts *TodoStore) Update(id int, text string, done bool) bool {
	for i, todo := range ts.todos {
		if todo.ID == id {
			if strings.TrimSpace(text) != "" {
				ts.todos[i].Text = text
			}
			ts.todos[i].Done = done
			fmt.Printf("✓ Updated todo #%d\n", id)
			return true
		}
	}
	fmt.Printf("Error: todo #%d not found\n", id)
	return false
}

func (ts *TodoStore) List() {
	if len(ts.todos) == 0 {
		fmt.Println("No todos yet!")
		return
	}
	fmt.Println("\n=== YOUR TODOS ===")
	for _, todo := range ts.todos {
		status := "☐"
		if todo.Done {
			status = "✓"
		}
		fmt.Printf("[%s] #%d: %s\n", status, todo.ID, todo.Text)
	}
}

// A slice expression is [start:end]
// [:i] = give me everything from beginning up to i, but don't include i
// [i:] give me everything starting at index i.
func (ts *TodoStore) Delete(id int) bool {
	for i, todo := range ts.todos {
		if todo.ID == id {
			ts.todos = append(ts.todos[:i], ts.todos[i+1:]...)
			fmt.Printf("✓ Deleted todo #%d\n", id)
			return true
		}
	}
	fmt.Printf("Error: todo #%d not found\n", id)
	return false
}

func readLine(scanner *bufio.Scanner) string {
	scanner.Scan()
	return scanner.Text()
}

func readInt(scanner *bufio.Scanner) (int, error) {
	line := readLine(scanner)
	return strconv.Atoi(strings.TrimSpace(line))
}

func readBool(scanner *bufio.Scanner) (bool, error) {
	line := strings.ToLower(strings.TrimSpace(readLine(scanner)))
	switch line {
	case "true", "t", "yes", "y", "1":
		return true, nil
	case "false", "f", "no", "n", "0":
		return false, nil
	default:
		return false, fmt.Errorf("invalid boolean: %s (use true/false)", line)
	}
}

func cli(store *TodoStore) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\n=== TODO CLI ===")
		fmt.Println("1. Add Todo")
		fmt.Println("2. List Todos")
		fmt.Println("3. Delete Todo")
		fmt.Println("4. Update Todo")
		fmt.Println("5. Exit")
		fmt.Print("\nChoose option: ")

		option, err := readInt(scanner)
		if err != nil {
			fmt.Println("Error: please enter a valid number")
			continue
		}

		switch option {
		case 1:
			fmt.Print("Enter todo text: ")
			text := readLine(scanner)

			fmt.Print("Mark as done? (true/false): ")
			done, err := readBool(scanner)
			if err != nil {
				fmt.Println(err)
				continue
			}
			store.Add(text, done)

		case 2:
			store.List()

		case 3:
			fmt.Print("Enter todo ID to delete: ")
			id, err := readInt(scanner)
			if err != nil {
				fmt.Println("Error: please enter a valid ID")
				continue
			}
			store.Delete(id)

		case 4:
			fmt.Print("Enter todo ID to update: ")
			id, err := readInt(scanner)
			if err != nil {
				fmt.Println("Error: please enter a valid ID")
				continue
			}

			fmt.Print("Enter new text (leave empty to keep current): ")
			text := readLine(scanner)

			fmt.Print("Update status? (true/false): ")
			done, err := readBool(scanner)
			if err != nil {
				fmt.Println(err)
				continue
			}
			store.Update(id, text, done)

		case 5:
			fmt.Println("Goodbye!")
			return

		default:
			fmt.Println("Error: invalid option, choose 1-5")
		}
	}
}

func main() {
	store := NewTodoStore()
	cli(store)
}
