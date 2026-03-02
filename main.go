package main

import ( 
	"fmt"
	"net/http"

)

func main() {
	fmt.Println("this is a web server ")

	http.HandleFunc("/",index)

	http.ListenAndServe(":8000",nil)
}


func index(w http.ResponseWriter, r *http.Request) {

w.Write([]byte("Hello World"))
w.Write([]byte(" hello owrld"))

}




