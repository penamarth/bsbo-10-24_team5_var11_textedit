// Package calllog records method signatures in the application's call log.
package calllog

import (
	"errors"
	"log"
	"os"
	"sync"
)

var (
	mu     sync.RWMutex
	logger *log.Logger
)

// Open enables logging to path, creating the file or appending to it.
// Only one log may be open at a time. The returned function disables logging
// and closes the file; it is safe to call more than once.
func Open(path string) (func() error, error) {
	mu.Lock()
	defer mu.Unlock()
	if logger != nil {
		return nil, errors.New("call log is already open")
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}
	logger = log.New(file, "", 0)
	var once sync.Once
	var closeErr error
	return func() error {
		once.Do(func() {
			mu.Lock()
			defer mu.Unlock()
			logger = nil
			closeErr = file.Close()
		})
		return closeErr
	}, nil
}

// Call writes a static method signature as one line. Before Open and after
// closing, it does nothing. Write errors do not interrupt the editor.
func Call(signature string) {
	mu.RLock()
	defer mu.RUnlock()
	if logger != nil {
		logger.Println(signature)
	}
}
