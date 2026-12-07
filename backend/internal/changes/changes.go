// Copyright (C) 2025 Austin Beattie
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License, or (at your option) any later version.

// Package changes tells connected clients when data changed, so they can
// reconcile instead of polling.
//
// Notifier implements the application's change port (core/change.Publisher):
// services and jobs call Changed after writes that changed data. ServeHTTP is
// the change stream that clients subscribe to.
//
// Signals carry no payload beyond a version number: clients re-read whatever
// they display. Bursts (a sync writing many notifications) coalesce into one
// event per delay window.
package changes

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Event is the data of the "hello" and "changed" events on the change stream.
type Event struct {
	// Version increases with every change; "hello" carries the current one.
	Version uint64 `json:"version"`
}

// DefaultDelay coalesces bursts of writes into a single event.
const DefaultDelay = 300 * time.Millisecond

const keepaliveInterval = 30 * time.Second

// Notifier fans out coalesced change signals. A nil *Notifier is valid and
// ignores calls, so producers don't need to check whether one is configured.
type Notifier struct {
	delay time.Duration

	mu          sync.Mutex
	version     uint64
	pending     bool
	subscribers map[chan uint64]struct{}
}

// New returns a notifier that emits at most one event per delay window.
func New(delay time.Duration) *Notifier {
	return &Notifier{delay: delay, subscribers: make(map[chan uint64]struct{})}
}

// Changed records that data may have changed. It never blocks.
func (n *Notifier) Changed() {
	if n == nil {
		return
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	n.version++
	if !n.pending {
		n.pending = true
		time.AfterFunc(n.delay, n.flush)
	}
}

func (n *Notifier) flush() {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.pending = false
	for ch := range n.subscribers {
		// Each subscriber holds at most the latest version; a slow reader
		// can't block writers or other readers.
		select {
		case <-ch:
		default:
		}
		ch <- n.version
	}
}

// Subscribe returns a channel of coalesced versions and a cancel function.
func (n *Notifier) Subscribe() (updates <-chan uint64, cancel func()) {
	ch := make(chan uint64, 1)
	n.mu.Lock()
	n.subscribers[ch] = struct{}{}
	n.mu.Unlock()
	return ch, func() {
		n.mu.Lock()
		delete(n.subscribers, ch)
		n.mu.Unlock()
	}
}

func (n *Notifier) current() uint64 {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.version
}

// ServeHTTP streams server-sent events: "hello" on connect, then "changed"
// with the latest version, plus keepalive comments.
func (n *Notifier) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rc := http.NewResponseController(w)
	// The stream outlives the server's per-request write timeout.
	if err := rc.SetWriteDeadline(time.Time{}); err != nil {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	updates, cancel := n.Subscribe()
	defer cancel()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no")
	send := func(format string, args ...any) bool {
		if _, err := fmt.Fprintf(w, format, args...); err != nil {
			return false
		}
		return rc.Flush() == nil
	}
	if !send("event: hello\ndata: {\"version\":%d}\n\n", n.current()) {
		return
	}
	keepalive := time.NewTicker(keepaliveInterval)
	defer keepalive.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case version := <-updates:
			if !send("event: changed\ndata: {\"version\":%d}\n\n", version) {
				return
			}
		case <-keepalive.C:
			if !send(": keepalive\n\n") {
				return
			}
		}
	}
}
