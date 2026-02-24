package appcontext

import (
	"context"
	"log"
	"sync"
)

// ApplicationContext is a struct that holds context and waitgroup for better testability
type ApplicationContext struct {
	ctx context.Context
	wg  sync.WaitGroup
}

func NewApplicationContext(ctx context.Context) *ApplicationContext {
	return &ApplicationContext{
		ctx: ctx,
	}
}

// Context provides the application context
func (a *ApplicationContext) Context() context.Context {
	return a.ctx
}

func (a *ApplicationContext) Go(fn func()) {
	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		fn()
	}()
}

// WgDone decrements the WaitGroup counter, signaling a goroutine has finished
func (a *ApplicationContext) WgDone() {
	a.wg.Done()
}

// WaitForShutdown waits for all goroutines to finish before allowing main to exit
func (a *ApplicationContext) WaitForShutdown() {
	a.wg.Wait() // Block until all goroutines are done
	log.Println("Gracefully shutting down")
}
