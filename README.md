# taskcli

A todo manager you run from the terminal. Tasks are saved to `~/.taskcli.json`.

## Setup

```bash
git clone https://github.com/bhagyanshgarg/taskcli.git && cd taskcli
go build -o taskcli .
go test ./...
```

## Usage

```
$ taskcli add "Learn slices"
Added task 1
$ taskcli add "Finish Lab 8"
Added task 2
$ taskcli list
1 [ ] Learn slices
2 [ ] Finish Lab 8
$ taskcli complete 1
Completed task 1
$ taskcli list --filter=pending
2 [ ] Finish Lab 8
$ taskcli delete 2
Deleted task 2
```

| Command | Behaviour |
|---|---|
| `add "<title>"` | Adds a task with the next ID; empty titles are rejected |
| `list [--filter=all\|pending\|done]` | Shows tasks (default `all`) |
| `complete <id>` | Marks a task done |
| `delete <id>` | Removes a task |

Errors go to standard error and the program exits with code 1.

## Layout

- `main.go` - parses arguments and prints results
- `task/` - the `Task` and `List` types and rules (Add, Complete, Delete, Filter)
- `store/` - loads and saves the list as JSON

## Tests

```bash
go vet ./...
go test -cover ./...
```
