// taskcli is a todo manager you run from the terminal.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/bhagyanshgarg/taskcli/store"
)

func main() {
	path, err := store.DefaultPath()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	if err := run(os.Args[1:], path, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// run executes one command against the list stored at path.
func run(args []string, path string, out io.Writer) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: taskcli <add|list|complete|delete> [args]")
	}

	list, err := store.Load(path)
	if err != nil {
		return err
	}

	switch args[0] {
	case "add":
		if len(args) != 2 {
			return fmt.Errorf(`usage: taskcli add "<title>"`)
		}
		t, err := list.Add(args[1])
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "Added task %d\n", t.ID)

	case "list":
		fs := flag.NewFlagSet("list", flag.ContinueOnError)
		filter := fs.String("filter", "all", "all, pending or done")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		tasks, err := list.Filter(*filter)
		if err != nil {
			return err
		}
		for _, t := range tasks {
			mark := " "
			if t.Done {
				mark = "x"
			}
			fmt.Fprintf(out, "%d [%s] %s\n", t.ID, mark, t.Title)
		}
		return nil // nothing changed, nothing to save

	case "complete", "delete":
		if len(args) != 2 {
			return fmt.Errorf("usage: taskcli %s <id>", args[0])
		}
		id, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("invalid id %q", args[1])
		}
		if args[0] == "complete" {
			err = list.Complete(id)
			if err == nil {
				fmt.Fprintf(out, "Completed task %d\n", id)
			}
		} else {
			err = list.Delete(id)
			if err == nil {
				fmt.Fprintf(out, "Deleted task %d\n", id)
			}
		}
		if err != nil {
			return err
		}

	default:
		return fmt.Errorf("unknown command %q", args[0])
	}

	return store.Save(path, list)
}
