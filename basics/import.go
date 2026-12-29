package basics

import (
	"fmt"
	"net/http"
)

func main() {
	fmt.Println("hello, this is a test")
	resp, err := http.Get("http://jsonplaceholder.typicode.com/posts/1")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer resp.Body.Close()
	fmt.Println("Response Status:", resp.Status)
}
