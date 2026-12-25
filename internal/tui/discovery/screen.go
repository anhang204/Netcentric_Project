// [DEMO FLOW 2 & 6 - TUI DISCOVER SCREEN (F1)]
// Calls GET /api/manga?q=... (-> Gin -> gRPC Catalog), displays full manga details, and forwards
// the selected manga to library.Screen.Add (POST /api/library). Also surfaces HTTP 503 cleanly
// when cmd/catalog is stopped during the outage demo.
package discovery

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/anhang204/Netcentric_Project/internal/contract"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type Screen struct {
	app      *tview.Application
	ctx      context.Context
	api      *contract.HTTPClient
	token    string
	onAdd    func(contract.Manga, func(error))
	view     *tview.Flex
	query    *tview.InputField
	list     *tview.List
	details  *tview.TextView
	feedback *tview.TextView
	items    []contract.Manga
}

func NewScreen(app *tview.Application, ctx context.Context, api *contract.HTTPClient, token string, onAdd func(contract.Manga, func(error))) *Screen {
	s := &Screen{
		app: app, ctx: ctx, api: api, token: token, onAdd: onAdd,
		query: tview.NewInputField().SetLabel("Title contains ").SetFieldWidth(32),
		list:  tview.NewList(), details: tview.NewTextView().SetWrap(true).SetDynamicColors(false),
		feedback: tview.NewTextView().SetWrap(true),
	}
	s.list.SetBorder(true).SetTitle(" Search Results ")
	s.details.SetBorder(true).SetTitle(" Manga Details ")
	s.list.SetChangedFunc(func(index int, _, _ string, _ rune) { s.showDetails(index) })
	search := func() { s.search() }
	s.query.SetDoneFunc(func(key tcell.Key) {
		if key == tcell.KeyEnter {
			search()
		}
	})
	form := tview.NewForm().AddFormItem(s.query)
	form.AddButton("Search", search).AddButton("Add selected to library", s.add)
	// Keyboard navigation inside results list: Enter adds selected manga; Esc returns to search form.
	s.list.SetInputCapture(func(key *tcell.EventKey) *tcell.EventKey {
		switch key.Key() {
		case tcell.KeyEnter:
			s.add()
		case tcell.KeyEsc:
			s.app.SetFocus(form)
		default:
			return key
		}
		return nil
	})
	s.view = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(form, 5, 0, true).
		AddItem(tview.NewFlex().AddItem(s.list, 0, 1, true).AddItem(s.details, 0, 2, false), 0, 1, true).
		AddItem(s.feedback, 2, 0, false)
	s.feedback.SetText("Search by title, or search with an empty query to browse all titles.")
	return s
}

func (s *Screen) View() tview.Primitive { return s.view }

// search queries GET /api/manga?q=... in a background goroutine and updates the list via QueueUpdateDraw.
func (s *Screen) search() {
	query := url.QueryEscape(strings.TrimSpace(s.query.GetText()))
	s.feedback.SetText("Searching catalog…")
	go func() {
		var result struct {
			Items []contract.Manga `json:"items"`
		}
		err := s.api.Do(s.ctx, http.MethodGet, "/api/manga?q="+query, s.token, nil, &result)
		if s.ctx.Err() != nil {
			return
		}
		s.app.QueueUpdateDraw(func() {
			if s.ctx.Err() != nil {
				return
			}
			s.items = result.Items
			s.list.Clear()
			for _, item := range s.items {
				// tview.Escape prevents bracketed text in titles/authors from being parsed as color tags.
				s.list.AddItem(tview.Escape(item.Title), tview.Escape(item.Author+" · "+item.Status), 0, nil)
			}
			if err != nil {
				// Displays controlled errors such as HTTP 503 when Catalog is stopped.
				s.feedback.SetText(err.Error())
				s.details.SetText("")
			} else if len(s.items) == 0 {
				s.feedback.SetText("No manga matched that title.")
				s.details.SetText("")
			} else {
				s.feedback.SetText(fmt.Sprintf("Found %d manga. Use arrows to select, Enter to add, or Esc to search again.", len(s.items)))
				s.showDetails(0)
				// Automatically move keyboard focus to search results so arrow keys + Enter work immediately.
				if s.view.HasFocus() {
					s.app.SetFocus(s.list)
				}
			}
		})
	}()
}

// showDetails renders all 7 required catalog fields for the highlighted manga.
func (s *Screen) showDetails(index int) {
	if index < 0 || index >= len(s.items) {
		s.details.SetText("")
		return
	}
	item := s.items[index]
	text := fmt.Sprintf("Title: %s\nAuthor: %s\nGenres: %s\nStatus: %s\nTotal chapters: %d\nID: %s\n\n%s",
		tview.Escape(item.Title), tview.Escape(item.Author), tview.Escape(strings.Join(item.Genres, ", ")),
		tview.Escape(item.Status), item.TotalChapters, tview.Escape(item.ID), tview.Escape(item.Description))
	s.details.SetText(text)
}

// add delegates adding the selected manga to library.Screen.Add (POST /api/library).
func (s *Screen) add() {
	index := s.list.GetCurrentItem()
	if index < 0 || index >= len(s.items) {
		s.feedback.SetText("Select a manga first.")
		return
	}
	if s.onAdd == nil {
		s.feedback.SetText("Library action is unavailable.")
		return
	}
	item := s.items[index]
	s.feedback.SetText("Adding " + tview.Escape(item.Title) + " to your library…")
	s.onAdd(item, func(err error) {
		if err != nil {
			s.feedback.SetText(err.Error())
			return
		}
		s.feedback.SetText("Added " + tview.Escape(item.Title) + " to My Library.")
	})
}
