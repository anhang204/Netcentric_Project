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
	onAdd    func(contract.Manga)
	view     *tview.Flex
	query    *tview.InputField
	list     *tview.List
	details  *tview.TextView
	feedback *tview.TextView
	items    []contract.Manga
}

func NewScreen(app *tview.Application, ctx context.Context, api *contract.HTTPClient, token string, onAdd func(contract.Manga)) *Screen {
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
	s.view = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(form, 5, 0, true).
		AddItem(tview.NewFlex().AddItem(s.list, 0, 1, true).AddItem(s.details, 0, 2, false), 0, 1, true).
		AddItem(s.feedback, 2, 0, false)
	s.feedback.SetText("Search by title, or search with an empty query to browse all titles.")
	return s
}

func (s *Screen) View() tview.Primitive { return s.view }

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
				s.list.AddItem(tview.Escape(item.Title), tview.Escape(item.Author+" · "+item.Status), 0, nil)
			}
			if err != nil {
				s.feedback.SetText(err.Error())
				s.details.SetText("")
			} else if len(s.items) == 0 {
				s.feedback.SetText("No manga matched that title.")
				s.details.SetText("")
			} else {
				s.feedback.SetText(fmt.Sprintf("Found %d manga. Select one to see its details.", len(s.items)))
				s.showDetails(0)
			}
		})
	}()
}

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
	s.onAdd(item)
}
