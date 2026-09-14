// Local-only draft preview, independent of the production database and updater.
package main

import (
	"log"
	"net/http"

	"github.com/Makepad-fr/rappelconsommation/publicpages"
)

func main() {
	mux := http.NewServeMux()
	if _, err := publicpages.Register(mux, true); err != nil {
		log.Fatal(err)
	}
	log.Println("Local preview: http://127.0.0.1:8088/assistance")
	log.Fatal(http.ListenAndServe("127.0.0.1:8088", mux))
}
