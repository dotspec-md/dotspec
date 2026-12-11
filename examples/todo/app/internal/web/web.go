// Package web presents the task list forms and maps application outcomes to HTTP.
package web

import (
	_ "embed"
	"errors"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/dotspec-md/dotspec/examples/todo/app/internal/application"
	"github.com/dotspec-md/dotspec/examples/todo/app/internal/planning"
	"github.com/dotspec-md/dotspec/examples/todo/app/internal/tasklists"
)

//go:embed list.html
var markup string

//go:embed list.css
var stylesheet []byte

var listPage = template.Must(template.New("list").Funcs(template.FuncMap{
	"listURL": listLocation,
	"longDate": func(day string) string {
		date, err := time.Parse(time.DateOnly, day)
		if err != nil {
			return day
		}
		return date.Format("Monday, January 2")
	},
}).Parse(markup))

var titles = map[string]string{
	"today": "Today", "open": "Open", "waiting": "Waiting",
	"completed": "Completed", "upcoming": "Upcoming", "search": "Search",
}

type handler struct{ app *application.Application }

func Handler(app *application.Application) http.Handler {
	h := handler{app: app}
	mux := http.NewServeMux()
	for _, path := range []string{"/{$}", "/open", "/lists", "/waiting", "/completed", "/upcoming", "/search"} {
		mux.HandleFunc("GET "+path, h.show)
	}
	mux.HandleFunc("GET /list.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		_, _ = w.Write(stylesheet)
	})
	mux.HandleFunc("POST /tasks", h.change)
	mux.HandleFunc("POST /tasks/{id}/{action}", h.change)
	mux.HandleFunc("POST /lists/create", h.change)
	mux.HandleFunc("POST /lists/rename", h.change)
	return mux
}

// A location identifies a view, including its list or search, across submissions.
type location struct {
	State, Title, Query, From string
}

func destination(raw string) location {
	u, err := url.ParseRequestURI(raw)
	if err == nil && !u.IsAbs() && u.Host == "" {
		switch u.Path {
		case "/":
			return location{State: "today", Title: titles["today"], From: "/"}
		case "/lists":
			name := u.Query().Get("name")
			if name == "" {
				name = "Inbox"
			}
			return location{State: "lists", Title: name, From: listLocation(name)}
		case "/search":
			q := strings.TrimSpace(u.Query().Get("q"))
			return location{State: "search", Title: titles["search"], Query: q, From: "/search?q=" + url.QueryEscape(q)}
		case "/open", "/waiting", "/completed", "/upcoming":
			state := strings.TrimPrefix(u.Path, "/")
			return location{State: state, Title: titles[state], From: u.Path}
		}
	}
	return location{State: "open", Title: titles["open"], From: "/open"}
}

func listLocation(name string) string {
	if name == "Inbox" {
		return "/lists"
	}
	return "/lists?name=" + url.QueryEscape(name)
}

type page struct {
	application.View
	location
	CaptureList string
	Draft       application.Command
	Error       string
	Saved       bool
	MissingList bool
	titles      map[string]int
	homes       map[[2]string]int
}

type row struct {
	planning.Item
	Day, From, Label, Error string
	ShowHome, ShowID        bool
	Draft                   tasklists.Change
}

// Keep controls concise unless two tasks on the page need distinguishing.
func (p *page) Row(item planning.Item) row {
	r := row{Item: item, Day: p.Day, From: p.From, Label: item.Title, ShowHome: p.State != "lists"}
	if p.titles[item.Title] > 1 {
		r.Label += " · " + item.ListName
		if p.homes[[2]string{item.Title, item.ListName}] > 1 {
			r.ShowID = true
			r.Label += " #" + strconv.FormatInt(item.ID, 10)
		}
	}
	if p.Error != "" && p.Draft.ID == item.ID {
		r.Error, r.Draft = p.Error, p.Draft.Change
	}
	return r
}

func (h handler) show(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, destination(r.URL.RequestURI()), application.Command{}, nil)
}

func (h handler) render(w http.ResponseWriter, r *http.Request, loc location, draft application.Command, invalid error) {
	filter := loc.Title
	if loc.State == "search" {
		filter = loc.Query
	}
	view, err := h.app.Review(r.Context(), loc.State, filter)
	if err != nil {
		storageError(w, err)
		return
	}
	if view.CalendarError != nil {
		log.Print(view.CalendarError)
	}
	p := &page{
		View: view, location: loc, Draft: draft, CaptureList: "Inbox",
		titles: make(map[string]int), homes: make(map[[2]string]int),
	}
	if loc.State == "lists" {
		p.CaptureList = loc.Title
		p.MissingList = loc.Title != "Inbox" && view.ListRevision == 0
	}
	if invalid != nil {
		p.Error = invalid.Error()
		if draft.Action == "" {
			p.CaptureList = draft.List
		}
	}
	for _, group := range [][]planning.Item{view.Tasks, view.Suggestions, view.Candidates} {
		for _, item := range group {
			p.titles[item.Title]++
			p.homes[[2]string{item.Title, item.ListName}]++
		}
	}
	slices.SortStableFunc(view.Candidates, func(a, b planning.Item) int {
		return strings.Compare(a.ListName, b.ListName)
	})
	if _, err := r.Cookie("task-saved"); err == nil {
		p.Saved = true
		http.SetCookie(w, &http.Cookie{Name: "task-saved", Path: "/", MaxAge: -1, HttpOnly: true})
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if invalid != nil {
		w.WriteHeader(http.StatusBadRequest)
	} else if p.MissingList {
		w.WriteHeader(http.StatusNotFound)
	}
	if err := listPage.Execute(w, p); err != nil {
		log.Print(err)
	}
}

func storageError(w http.ResponseWriter, err error) {
	log.Print(err)
	http.Error(w, "Could not access the task list.", http.StatusInternalServerError)
}

func (h handler) change(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Could not read the form.", http.StatusBadRequest)
		return
	}
	action := r.PathValue("action")
	var id int64
	switch r.URL.Path {
	case "/lists/create":
		action = "create-list"
	case "/lists/rename":
		action = "rename-list"
	case "/tasks":
	default:
		var err error
		id, err = strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id < 1 || action == "create-list" || action == "rename-list" {
			http.NotFound(w, r)
			return
		}
	}
	form := r.PostForm
	loc := destination(form.Get("from"))
	revision, err := strconv.ParseInt(form.Get("revision"), 10, 64)
	if err != nil && (id > 0 || action == "rename-list") {
		http.Error(w, "Refresh the list before trying again.", http.StatusBadRequest)
		return
	}
	cmd := application.Command{
		Change: tasklists.Change{
			ID:         id,
			Action:     action,
			Title:      form.Get("title"),
			List:       form.Get("list"),
			Home:       form.Get("home"),
			WaitingFor: form.Get("waiting_for"),
			FollowUp:   form.Get("follow_up"),
			Deadline:   form.Get("deadline"),
		},
		ExpectedState:    form.Get("view"),
		ExpectedDay:      form.Get("day"),
		ExpectedRevision: revision,
		ChooseToday:      form.Get("choose_today") == "1",
	}
	if err := h.app.Change(r.Context(), cmd); err != nil {
		h.changeError(w, r, loc, cmd, err)
		return
	}
	switch action {
	case "create-list", "rename-list":
		loc.From = listLocation(strings.TrimSpace(cmd.List))
	case "":
		// A quick capture can land in a different list from the one on screen.
		if loc.State != "open" && loc.From != listLocation(cmd.List) && !(loc.State == "today" && cmd.ChooseToday) {
			http.SetCookie(w, &http.Cookie{Name: "task-saved", Value: "1", Path: "/", MaxAge: 10, HttpOnly: true, SameSite: http.SameSiteLaxMode})
		}
	}
	http.Redirect(w, r, loc.From, http.StatusSeeOther)
}

func (h handler) changeError(w http.ResponseWriter, r *http.Request, loc location, cmd application.Command, err error) {
	var conflict *application.Conflict
	switch {
	case errors.As(err, &conflict):
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusConflict)
		if err := listPage.ExecuteTemplate(w, "conflict", conflict.Current); err != nil {
			log.Print(err)
		}
	case errors.Is(err, tasklists.ErrUnknown):
		http.NotFound(w, r)
	case errors.Is(err, application.ErrMissing):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, application.ErrDay), errors.Is(err, application.ErrListChanged):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, tasklists.ErrTitle), errors.Is(err, tasklists.ErrList),
		errors.Is(err, tasklists.ErrDuplicateList), errors.Is(err, tasklists.ErrFollowUp), errors.Is(err, tasklists.ErrDeadline):
		h.render(w, r, loc, cmd, err)
	default:
		storageError(w, err)
	}
}
