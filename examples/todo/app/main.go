// Command todo serves one person's task list on the loopback interface.
package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/dotspec-md/dotspec/examples/todo/app/internal/application"
	"github.com/dotspec-md/dotspec/examples/todo/app/internal/calendar"
	"github.com/dotspec-md/dotspec/examples/todo/app/internal/web"
	_ "github.com/ncruces/go-sqlite3/driver"
)

func main() {
	file := flag.String("db", "todo.sqlite", "SQLite database file")
	port := flag.Int("port", 8080, "loopback port (0 selects an available port)")
	calendarPath := flag.String("calendar", "", "optional local appointments CSV (date,start,end,title)")
	day := flag.String("day", "", "fixed local day for demonstrations (YYYY-MM-DD)")
	flag.Parse()
	if err := serve(*file, *port, *calendarPath, *day); err != nil {
		log.Fatal(err)
	}
}

func serve(file string, port int, calendarPath, day string) error {
	db, err := sql.Open("sqlite3", file)
	if err != nil {
		return err
	}
	defer db.Close()
	service, err := application.New(db, calendar.CSV(calendarPath), day)
	if err != nil {
		return err
	}
	mux := web.Handler(service)
	listener, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return err
	}
	host := listener.Addr().String()
	protected := http.NewCrossOriginProtection().Handler(mux)
	server := &http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host {
			http.Error(w, "Use the local address printed at startup.", http.StatusForbidden)
			return
		}
		protected.ServeHTTP(w, r)
	})}
	fmt.Printf("http://%s\n", host)
	return server.Serve(listener)
}
