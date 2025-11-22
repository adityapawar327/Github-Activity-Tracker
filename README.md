# GitHub Activity Tracker

A command-line interface (CLI) tool written in Go to fetch and display recent GitHub user activity using the GitHub API.

## Features

- ✅ Fetch recent activity for any GitHub user
- ✅ Display various event types:
  - Push events (commits)
  - Issues (opened, closed, reopened)
  - Pull requests (opened, closed, merged)
  - Stars (watch events)
  - Forks
  - Repository creation
  - Branch/tag creation
  - Issue comments
- ✅ Clean, formatted terminal output
- ✅ Proper error handling for invalid usernames and API failures
- ✅ No external dependencies (uses only Go standard library)

## Requirements

- Go 1.16 or higher

## Installation

### Option 1: Run directly with Go

```bash
go run main.go <username>
```

### Option 2: Build executable

```bash
go build -o github-activity.exe main.go
```

Then run:

```bash
./github-activity.exe <username>
```

## Usage

```bash
github-activity <username>
```

### Examples

```bash
# View Linus Torvalds' activity
github-activity torvalds

# View activity for any GitHub user
github-activity kamranahmedse
```

### Sample Output

```
- Closed an issue in kamranahmedse/developer-roadmap
- Commented on an issue in kamranahmedse/developer-roadmap
- Pushed 3 commits to kamranahmedse/developer-roadmap
- Opened a pull request in redis/redis
- Starred antirez/redis
- Forked torvalds/linux
- Created repository username/new-project
```

## Error Handling

The tool handles various error scenarios:

- **Invalid username**: Displays "User not found."
- **Network errors**: Shows connection error details
- **API failures**: Reports HTTP status codes
- **No activity**: Displays "No recent activity found."

## API Information

This tool uses the GitHub Events API:
- Endpoint: `https://api.github.com/users/<username>/events`
- Rate limit: 60 requests per hour for unauthenticated requests
- Returns up to 30 most recent public events

## Project Structure

```
.
├── main.go       # Main application code
├── go.mod        # Go module file
└── README.md     # This file
```

## Implementation Details

- **Language**: Go
- **HTTP Client**: Standard library `net/http`
- **JSON Parsing**: Standard library `encoding/json`
- **No external dependencies**: Pure Go implementation

## Event Types Supported

| Event Type | Description |
|------------|-------------|
| PushEvent | Commits pushed to a repository |
| IssuesEvent | Issue opened, closed, or reopened |
| PullRequestEvent | Pull request opened, closed, or merged |
| WatchEvent | Repository starred |
| ForkEvent | Repository forked |
| CreateEvent | Repository, branch, or tag created |
| IssueCommentEvent | Comment on an issue |

## Development

### Code Structure

The application consists of:
- Type definitions for GitHub API responses
- HTTP request handling with error checking
- JSON unmarshaling into Go structs
- Event type switching for formatted output
- Helper function for text capitalization

### Future Enhancements

Potential features for advanced versions:
- Filter events by type (e.g., only show commits)
- Date range filtering
- Caching to reduce API calls
- Authentication for higher rate limits
- More detailed event information
- Export to JSON/CSV format
- Colorized terminal output

## License

This project is open source and available for educational purposes.

## Author

Built as a solution for the [roadmap.sh GitHub User Activity project](https://roadmap.sh/projects/github-user-activity).
