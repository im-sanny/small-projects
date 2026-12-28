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

const markEnv = "REMINDER_MARKED"

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: %s <time> <message>\n", os.Args[0])
		os.Exit(1)
	}

	now := time.Now()
	w := when.New(nil)
	w.Add(en.All...)
	w.Add(common.All...)

	t, err := w.Parse(os.Args[1], now)
	if err != nil || t == nil {
		fmt.Fprintf(os.Stderr, "Error: cannot parse time '%s'\n", os.Args[1])
		os.Exit(2)
	}

	if now.After(t.Time) {
		fmt.Fprintf(os.Stderr, "Error: time must be in the future\n")
		os.Exit(3)
	}

	diff := t.Time.Sub(now)
	message := strings.Join(os.Args[2:], " ")

	// If already marked, this is the waiting process
	if os.Getenv(markEnv) == "1" {
		time.Sleep(diff)
		if err := beeep.Alert("Reminder", message, ""); err != nil {
			fmt.Fprintf(os.Stderr, "Notification error: %v\n", err)
			os.Exit(4)
		}
		return
	}

	// First run: spawn a new process to wait
	cmd := exec.Command(os.Args[0], os.Args[1:]...)
	cmd.Env = append(os.Environ(), markEnv+"=1")

	if err := cmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to schedule: %v\n", err)
		os.Exit(5)
	}

	fmt.Printf("✓ Reminder set: \"%s\" in %v\n", message, diff.Round(time.Second))
}
