package main

import (
	"fmt"
	"io"
	"net/http"
)

func main() {

	resp, err := http.DefaultClient.Get("http://127.0.0.1:8080/hello")
	if err != nil {
		panic(err)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(data))
}
