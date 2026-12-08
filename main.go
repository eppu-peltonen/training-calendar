// Command training-calendar serves the training diary as server-rendered HTML.
package main

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"time"
)

var dayPage = template.Must(template.New("day").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Training calendar</title>
</head>
<body>
<main>
<h1>{{.Format "Monday 2 January 2006"}}</h1>
<p>No training yet.</p>
</main>
</body>
</html>
`))

// newHandler returns the app's routes; now supplies the current time.
func newHandler(now func() time.Time) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := dayPage.Execute(w, now()); err != nil {
			log.Printf("render day: %v", err)
		}
	})
	return mux
}

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "localhost:8080"
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           newHandler(time.Now),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("listening on http://%s", addr)
	log.Fatal(srv.ListenAndServe())
}
