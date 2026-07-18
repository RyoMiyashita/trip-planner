package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"

	"github.com/miyazi/trip-planner/apps/api/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	direction := "up"
	if len(os.Args) > 1 {
		direction = os.Args[1]
	}

	url := fmt.Sprintf("mysql://%s:%s@%s:%s/%s",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	var args []string
	switch direction {
	case "up":
		args = []string{"migrate", "apply", "--dir", "file://migrations", "--url", url}
	case "baseline":
		if len(os.Args) < 3 {
			log.Fatal("baseline requires a version argument, e.g.: baseline 20260312200004")
		}
		args = []string{"migrate", "apply", "--dir", "file://migrations", "--url", url, "--baseline", os.Args[2]}
	case "down":
		args = []string{"migrate", "down", "--dir", "file://migrations", "--url", url, "--dev-url", fmt.Sprintf("docker://mysql/8/%s", cfg.DBName)}
	default:
		log.Fatalf("Unknown direction: %s (use up or down)", direction)
	}

	cmd := exec.Command("atlas", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		log.Fatalf("atlas migrate %s: %v", direction, err)
	}
}
