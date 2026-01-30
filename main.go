package main

import ( 
	"log"
	"fmt"
	"net/http"

)
func main()  {
	log.Printf("Hi\n")

	server := &http.Server{
    Addr : ":8080",
	}
	http.HandleFunc("/" , func (w http.ResponseWriter , r *http.Request)  {
		fmt.Fprintf(w , "Ok")
	})
	server.ListenAndServe()
}
