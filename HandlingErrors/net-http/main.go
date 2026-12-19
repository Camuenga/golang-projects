/*package main

import (
    "fmt"
    "log"
    "net/http"
)

func main() {
    mux := http.NewServeMux()
    mux.HandleFunc("GET /blog", handleBlogRequest)

    err := http.ListenAndServe(":8080", mux)
    if err != nil {
        log.Fatal("Error occurred while starting the server: ", err)
    }
}

func handleBlogRequest(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "List of blog posts")
}*/

package main

import (
    "bytes"
    "log"
    "net/http"
)

func main() {
    // Make POST request here
    jsonData := []byte(`{"title":"New Blog Post","content":"This is the content of the new blog post."}`)

    buffer := bytes.NewBuffer(jsonData)

    resp, err := http.Post("http://localhost:4001/data", "application/json", buffer)

    if err != nil {
        log.Fatal(err)
    }

    defer resp.Body.Close()

}
