package main

import (
	"context"
	"testing"
)

func TestDispatch(t *testing.T) {
	if run(context.Background(), []string{"unknown"}) == nil {
		t.Fatal("accepted invalid command")
	}
}
