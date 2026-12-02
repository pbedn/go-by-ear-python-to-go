package main

import (
	"context"
	"fmt"
	"time"
)

type requestIDKey struct{}

func wait(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func main() {
	root := context.WithValue(context.Background(), requestIDKey{}, "r-42")
	parent, cancelParent := context.WithCancel(root)
	defer cancelParent()
	child, cancelChild := context.WithTimeout(parent, time.Hour)
	defer cancelChild()
	sibling, cancelSibling := context.WithCancel(parent)
	defer cancelSibling()
	cancelChild()
	<-child.Done()
	fmt.Println("child:", child.Err(), "parent:", parent.Err(), "sibling:", sibling.Err())
	cancelParent()
	<-sibling.Done()
	fmt.Println("sibling:", sibling.Err())
	fmt.Println("request ID:", child.Value(requestIDKey{}))
	expired, cancelExpired := context.WithDeadline(root, time.Now().Add(-time.Second))
	defer cancelExpired()
	fmt.Println("expired:", wait(expired, time.Hour))
}
