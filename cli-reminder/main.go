package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/gen2brain/beeep"
	"github.com/olebedev/when"
	"github.com/olebedev/when/rules/common"
	"github.com/olebedev/when/rules/en"
)

const (
	markName  = "Golang_ Reminder"
	markValue = "1"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s <time> <message>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Example: %s \"14:30\" \"Take a break\"\n", os.Args[0])
		os.Exit(1)
	}

	timeStr := os.Args[1]
	message := strings.Join(os.Args[2:], " ")

	if message == "" {
		fmt.Fprintf(os.Stderr, "Error: message cannot be empty\n")
		os.Exit(1)
	}

	now := time.Now()
	w := when.New(nil)
	w.Add(en.All...)
	w.Add(common.All...)

	t, err := w.Parse(timeStr, now)
	if err != nil {
		fmt.Println(err)
		os.Exit(2)
	}

	if t == nil {
		fmt.Printf("unable to parse time!")
		os.Exit(2)
	}

	if now.After(t.Time) {
		fmt.Println("set a future time")
		os.Exit(3)
	}

	diff := t.Time.Sub(now)

	if os.Getenv(markName) == markValue {
		time.Sleep(diff)
		err := beeep.Alert("Reminder", strings.Join(os.Args[2:], " "), " ")
		if err != nil {
			fmt.Println(err)
			os.Exit(4)
		}
	} else {
		cmd := exec.Command(os.Args[0], os.Args[1:]...)
		cmd.Env = append(os.Environ(), fmt.Sprintf("%s=%s", markName, markValue))
		if err := cmd.Start(); err != nil {
			fmt.Println(err)
			os.Exit(5)
		}
		fmt.Println("Reminder will be displayed After", diff.Round(time.Second))
		os.Exit(0)
	}
}
