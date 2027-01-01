package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"time"

	"github.com/urfave/cli/v3"
)

func main() {
	cmd := &cli.Command{
		Name:  "health-checker",
		Usage: "A tiny tool that checks if a website is running or down",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "domain",
				Aliases:  []string{"d"},
				Usage:    "Domain name to check",
				Required: true,
			},
			&cli.StringFlag{
				Name:    "port",
				Aliases: []string{"p"},
				Usage:   "Port number to check (default: 80)",
				Value:   "80",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			domain := cmd.String("domain")
			port := cmd.String("port")

			status, err := CheckHealth(domain, port)
			if err != nil {
				return fmt.Errorf("failed to check %s:%s - %w", domain, port, err)
			}

			fmt.Println(status)
			return nil
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}

// CheckHealth checks if a domain is reachable on the specified port
func CheckHealth(domain, port string) (string, error) {
	address := net.JoinHostPort(domain, port)

	// Set a timeout to prevent hanging
	timeout := 5 * time.Second
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return fmt.Sprintf("❌ %s:%s is DOWN", domain, port), err
	}
	defer conn.Close()

	return fmt.Sprintf("✅ %s:%s is UP", domain, port), nil
}

// go run . --d discord.com
