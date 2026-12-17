package shell

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/anhang204/Netcentric_Project/internal/contract"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func TestSessionKeyboardSearchAndAdd(t *testing.T) {
	posted := make(chan string, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "GET /api/manga":
			fmt.Fprint(w, `{"items":[{"id":"first","title":"First"},{"id":"second","title":"Second"}]}`)
		case "GET /api/library":
			fmt.Fprint(w, `{"items":[]}`)
		case "POST /api/library":
			var input contract.AddMangaRequest
			if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			posted <- input.MangaID
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(contract.LibraryEntry{MangaID: input.MangaID, Status: contract.PlanToRead, Version: 1})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	t.Setenv("TCP_ADDR", "127.0.0.1:1")
	t.Setenv("UDP_ADDR", "127.0.0.1:1")
	ctx, cancel := context.WithCancel(context.Background())
	app := tview.NewApplication()
	screen := tcell.NewSimulationScreen("UTF-8")
	app.SetScreen(screen)
	screen.SetSize(100, 32)
	var cancelSession context.CancelFunc
	showSession(app, ctx, contract.NewHTTPClient(server.URL), server.URL, "test-token", &cancelSession, func() {})
	exited := make(chan error, 1)
	go func() { exited <- app.Run() }()
	defer func() {
		cancel()
		app.Stop()
		select {
		case err := <-exited:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(time.Second):
			t.Error("TUI did not stop")
		}
	}()

	wait := func(description string, condition func() bool) {
		t.Helper()
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); {
			var ok bool
			app.QueueUpdate(func() { ok = condition() })
			if ok {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("did not reach %s", description)
	}
	press := func(key tcell.Key) { app.QueueEvent(tcell.NewEventKey(key, 0, tcell.ModNone)) }
	wait("Discover menu button", func() bool {
		button, ok := app.GetFocus().(*tview.Button)
		return ok && button.GetLabel() == "Discover"
	})
	press(tcell.KeyEnter)
	wait("search input", func() bool {
		_, ok := app.GetFocus().(*tview.InputField)
		return ok
	})
	press(tcell.KeyEnter)
	wait("two keyboard-selectable search results", func() bool {
		list, ok := app.GetFocus().(*tview.List)
		return ok && list.GetItemCount() == 2
	})
	press(tcell.KeyDown)
	press(tcell.KeyEnter)
	select {
	case id := <-posted:
		if id != "second" {
			t.Fatalf("wrong manga added: %s", id)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Enter did not add the selected manga")
	}
	wait("confirmation on Discover screen", func() bool {
		cells, _, _ := screen.GetContents()
		var text strings.Builder
		for _, cell := range cells {
			text.WriteString(string(cell.Runes))
		}
		return strings.Contains(text.String(), "Added Second to My Library.")
	})
	press(tcell.KeyF3)
	wait("discussion room input", func() bool {
		field, ok := app.GetFocus().(*tview.InputField)
		return ok && field.GetLabel() == "Room"
	})
	press(tcell.KeyF6)
	wait("menu focus", func() bool { _, ok := app.GetFocus().(*tview.Button); return ok })
}
