// [DEMO FLOW 3 & 7 - TUI TCP PROGRESS CLIENT (:9090)]
// Connects to Backend TCP :9090 right after login, authenticates with a newline-delimited JWT frame,
// receives live progress_updated pushes from sibling logins, and auto-reconnects + reloads on drops.
package library

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/anhang204/Netcentric_Project/internal/contract"
)

var errAuthRejected = errors.New("progress authentication rejected")

// RunTCP runs in a background goroutine for the lifetime of the login session.
func (s *Screen) RunTCP(address string) {
	// Initial HTTP reload so the user sees their saved library immediately even if TCP is still connecting.
	go s.reload()
	for s.ctx.Err() == nil {
		if s.connection != nil {
			s.queue(func() { s.connection("Connecting") })
		}
		err := s.receive(address)
		// If the backend explicitly rejected the JWT (e.g. token expired), stop reconnecting and prompt re-login.
		if errors.Is(err, errAuthRejected) {
			s.queue(func() {
				if s.connection != nil {
					s.connection("Sign in again")
				}
				s.feedback.SetText("Sign in again to receive progress updates.")
			})
			return
		}
		s.queue(func() {
			if s.connection != nil {
				s.connection("Disconnected")
			}
			if err != nil {
				s.feedback.SetText("Progress connection interrupted. Reconnecting…")
			}
		})
		// Back off 2 seconds before reconnecting, aborting immediately on Logout (s.ctx.Done()).
		select {
		case <-s.ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
	}
}

// receive runs one TCP connection lifecycle: dial -> auth handshake -> HTTP reconcile -> read push loop.
func (s *Screen) receive(address string) error {
	// Step 1: Dial backend TCP :9090 with 3s connect timeout.
	dialer := net.Dialer{Timeout: 3 * time.Second}
	conn, err := dialer.DialContext(s.ctx, "tcp", address)
	if err != nil {
		return err
	}
	defer conn.Close()
	// Bind socket closure to session context so Logout unblocks ReadSlice('\n') immediately.
	stop := context.AfterFunc(s.ctx, func() { conn.Close() })
	defer stop()
	// Step 2: Send {"type":"auth","token":"<jwt>"}\n and wait up to 5s for auth_ok / auth_rejected.
	conn.SetDeadline(time.Now().Add(5 * time.Second))
	if err := json.NewEncoder(conn).Encode(contract.TCPAuth{Type: "auth", Token: s.token}); err != nil {
		return err
	}
	frames := bufio.NewReaderSize(conn, 8192)
	line, err := frames.ReadSlice('\n')
	var auth contract.TCPAuth
	if err != nil || json.Unmarshal(line, &auth) != nil {
		return fmt.Errorf("TCP authentication failed")
	}
	if auth.Type == "auth_rejected" {
		return errAuthRejected
	}
	if auth.Type != "auth_ok" {
		return fmt.Errorf("unexpected TCP authentication reply")
	}
	// Step 3: Clear handshake deadline and reconcile via HTTP GET /api/library to recover any updates
	// committed while TCP was disconnected (version check in accept() keeps this idempotent).
	conn.SetDeadline(time.Time{})
	if s.connection != nil {
		s.queue(func() { s.connection("Connected") })
	}
	go s.reload()
	// Step 4: Continuously read newline-delimited progress_updated JSON frames pushed by sibling sessions.
	for {
		line, err := frames.ReadSlice('\n')
		if err != nil {
			return err
		}
		var event contract.ProgressEvent
		if json.Unmarshal(line, &event) != nil || event.Type != "progress_updated" {
			continue
		}
		// Apply on the tview UI loop only if event.Version is newer than local state.
		s.queue(func() {
			entry := contract.LibraryEntry{
				MangaID: event.MangaID, CurrentChapter: event.Chapter, Status: event.Status,
				UpdatedAt: event.UpdatedAt, Version: event.Version,
			}
			if s.accept(entry) {
				s.drawList()
				s.feedback.SetText(fmt.Sprintf("Updated %s to chapter %d from another session.", entry.MangaID, entry.CurrentChapter))
			}
		})
	}
}
