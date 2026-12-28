package main

import (
	"fmt"
	"github.com/ant0ine/go-urlrouter"
	"log"
	"net/http"
)

func Hello(w http.ResponseWriter, req *http.Request, params map[string]string) {
	fmt.Fprintf(w, "Hello %s", params["name"])
}

func Bonjour(w http.ResponseWriter, req *http.Request, params map[string]string) {
	fmt.Fprintf(w, "Bonjour %s", params["name"])
}

func newHandler() http.Handler {

	router := urlrouter.Router{
		Routes: []urlrouter.Route{
			urlrouter.Route{
				PathExp: "/hello/:name",
				Dest:    Hello,
			},
			urlrouter.Route{
				PathExp: "/bonjour/:name",
				Dest:    Bonjour,
			},
		},
	}

	router.Start()

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		route, params := router.FindRouteFromURL(r.URL)
		if route == nil {
			http.NotFound(w, r)
			return
		}
		handler := route.Dest.(func(http.ResponseWriter, *http.Request, map[string]string))
		handler(w, r, params)
	})
	return mux
}

func main() {
	log.Fatal(http.ListenAndServe(":8080", newHandler()))
}
