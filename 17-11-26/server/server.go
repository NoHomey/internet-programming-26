package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"

	"Nov_17_2026/shared/data"
)

var collection = []data.Data{
	{Id: "123", Value: 9},
}

func main() {
	l, err := net.Listen("tcp4", "0.0.0.0:8080")
	if err != nil {
		panic(err)
	}

	http.Handle("/hello", http.HandlerFunc(func(resp http.ResponseWriter, req *http.Request) {
		n, err := resp.Write([]byte("World"))
		if err != nil || n != 5 {
			fmt.Println(n, err)
			resp.WriteHeader(http.StatusExpectationFailed)
			return
		}
		resp.WriteHeader(http.StatusOK)
	}))

	http.Handle("/collection", http.HandlerFunc(func(resp http.ResponseWriter, req *http.Request) {
		switch req.Method {
		case http.MethodGet:
			data, err := json.Marshal(collection)
			if err != nil {
				resp.WriteHeader(http.StatusInternalServerError)
				return
			}
			n, err := resp.Write(data)
			if err != nil || n != len(data) {
				fmt.Println("failed to send data", n, err)
				resp.WriteHeader(http.StatusInternalServerError)
				return
			}
			resp.WriteHeader(http.StatusOK)
		case http.MethodPost:

		default:
			resp.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))

	err = http.Serve(l, nil)
	if err != nil {
		panic(err)
	}
}
