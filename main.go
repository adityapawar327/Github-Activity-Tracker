package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

type Repo struct {
	Name string `json:"name"`
}

type Commit struct {
	Sha     string `json:"sha"`
	Message string `json:"message"`
}

type Payload struct {
	Action  string   `json:"action"`
	Ref     string   `json:"ref"`
	RefType string   `json:"ref_type"`
	Size    int      `json:"size"`
	Commits []Commit `json:"commits"`
}

type Event struct {
	Type    string  `json:"type"`
	Repo    Repo    `json:"repo"`
	Payload Payload `json:"payload"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: github-activity <username>")
		os.Exit(1)
	}

	username := os.Args[1]
	url := fmt.Sprintf("https://api.github.com/users/%s/events", username)

	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("Error fetching data: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		fmt.Println("User not found.")
		os.Exit(1)
	}

	if resp.StatusCode != 200 {
		fmt.Printf("Error: Received status code %d\n", resp.StatusCode)
		os.Exit(1)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response: %v\n", err)
		os.Exit(1)
	}

	var events []Event
	if err := json.Unmarshal(body, &events); err != nil {
		fmt.Printf("Error parsing JSON: %v\n", err)
		os.Exit(1)
	}

	if len(events) == 0 {
		fmt.Println("No recent activity found.")
		return
	}

	for _, event := range events {
		switch event.Type {
		case "PushEvent":
			count := event.Payload.Size
			if count == 0 {
				count = len(event.Payload.Commits)
			}
			fmt.Printf("- Pushed %d commits to %s\n", count, event.Repo.Name)
		case "IssuesEvent":
			action := capitalize(event.Payload.Action)
			fmt.Printf("- %s an issue in %s\n", action, event.Repo.Name)
		case "WatchEvent":
			fmt.Printf("- Starred %s\n", event.Repo.Name)
		case "ForkEvent":
			fmt.Printf("- Forked %s\n", event.Repo.Name)
		case "CreateEvent":
			if event.Payload.RefType == "repository" {
				fmt.Printf("- Created repository %s\n", event.Repo.Name)
			} else {
				fmt.Printf("- Created %s %s in %s\n", event.Payload.RefType, event.Payload.Ref, event.Repo.Name)
			}
		case "PullRequestEvent":
			action := capitalize(event.Payload.Action)
			fmt.Printf("- %s a pull request in %s\n", action, event.Repo.Name)
		case "IssueCommentEvent":
			fmt.Printf("- Commented on an issue in %s\n", event.Repo.Name)
		default:
			// Optional: Print other event types or ignore them
			// fmt.Printf("- %s in %s\n", event.Type, event.Repo.Name)
		}
	}
}

func capitalize(s string) string {
	if len(s) == 0 {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
