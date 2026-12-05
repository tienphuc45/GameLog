package main

import (
	"fmt"
	"os"
	"sync"
)

// rotatingLog keeps gamelog.log under maxBytes, with `keep` older files (.1, .2…).
type rotatingLog struct {
	mu       sync.Mutex
	path     string
	maxBytes int64
	keep     int
	f        *os.File
	size     int64
}

func newRotatingLog(path string, maxBytes int64, keep int) *rotatingLog {
	r := &rotatingLog{path: path, maxBytes: maxBytes, keep: keep}
	r.open()
	return r
}

func (r *rotatingLog) open() {
	f, err := os.OpenFile(r.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	r.f = f
	if fi, err := f.Stat(); err == nil {
		r.size = fi.Size()
	}
}

func (r *rotatingLog) rotate() {
	if r.f != nil {
		r.f.Close()
	}
	for i := r.keep - 1; i >= 1; i-- {
		_ = os.Rename(fmt.Sprintf("%s.%d", r.path, i), fmt.Sprintf("%s.%d", r.path, i+1))
	}
	_ = os.Rename(r.path, r.path+".1")
	r.size = 0
	r.open()
}

func (r *rotatingLog) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.f == nil {
		return len(p), nil
	}
	if r.size+int64(len(p)) > r.maxBytes {
		r.rotate()
	}
	n, err := r.f.Write(p)
	r.size += int64(n)
	return n, err
}
