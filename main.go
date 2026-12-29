package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sort"
	"syscall"
)

type command func(context.Context, []string) error

var commands = map[string]command{}

func run(ctx context.Context, args []string) error {
	if len(args) > 0 && commands[args[0]] != nil {
		return commands[args[0]](ctx, args[1:])
	}
	var names []string
	for k := range commands {
		names = append(names, k)
	}
	sort.Strings(names)
	fmt.Println("NexusStream | commands:", names)
	if len(args) > 0 && args[0] != "help" {
		return fmt.Errorf("unknown command %q", args[0])
	}
	return nil
}
func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := run(ctx, os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}
