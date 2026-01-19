package main

import (
	"flag"

	"net/http"
)

var addr = flag.String("addr", ":8082", "http service address")

func main() {
	flag.Parse()
	hub := newHub()

	go hub.run()
	http.HandleFunc("/", serverhome)
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {

		serveWs(hub, w, r)
	})

	err := http.ListenAndServe(*addr, nil)
	if err != nil {
		panic(err)
	}

}
func serverhome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "404 not found", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "404 not found", http.StatusNotFound)
		return
	}
	http.ServeFile(w, r, "./home.html")

}
