package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

var KV_URL = "http://localhost:6969"

func helpCommand() {
	fmt.Printf("Usage: [set | get | update]\n")

	fmt.Printf("%-22s : %s\n", "set <KEY> <VALUE>", "inserts a new key value. eg: set userId 1")
	fmt.Printf("%-22s : %s\n", "get <KEY>", "get the value of the key. eg: get userId")
	fmt.Printf("%-22s : %s\n", "update <KEY> <VALUE>", "updates the value of the key. eg: update userId 2")
}

func callKV(apiPath string, method string, body map[string]string) {
	url := KV_URL + apiPath

	client := &http.Client{}

	if method == "POST" || method == "PUT" {
		body, _ := json.Marshal(body)
		httpResp, err := client.Post(url, "application/json", bytes.NewBuffer(body))
		if err != nil {
			fmt.Println("ERR!!", err)
			return
		}
		defer httpResp.Body.Close()

		bodyBytes, _ := io.ReadAll(httpResp.Body)
		fmt.Println(string(bodyBytes))
		return
	}

	httpResp, err := client.Get(url)

	if err != nil {
		fmt.Println("ERR!!", err)
		return
	}

	defer httpResp.Body.Close()

	bodyBytes, _ := io.ReadAll(httpResp.Body)
	fmt.Println(string(bodyBytes))
}

func main() {
	args := os.Args[1:]
	rootCmd := strings.ToUpper(args[0:1][0])

	switch rootCmd {
	case "HELP":
		helpCommand()
		return
	case "GET":
		if len(args) == 1 {
			fmt.Println("Empty key!!!")
			return
		}

		key := args[1]
		callKV(fmt.Sprintf("/get?key=%s", key), "GET", nil)
	case "SET":
		if len(args) == 1 {
			fmt.Println("Empty key!!!")
			return
		}
		key := args[1]
		if len(args) == 2 {
			fmt.Printf("Empty value for the key %s!!! \n", key)
			return
		}
		value := args[2]
		body := map[string]string{
			"key":   key,
			"value": value,
		}

		callKV("/set", "POST", body)
	case "UPDATE":
		if len(args) == 1 {
			fmt.Println("Empty key!!!")
			return
		}
		key := args[1]
		if len(args) == 2 {
			fmt.Printf("Empty value for the key %s!!! \n", key)
			return
		}
		value := args[2]
		body := map[string]string{
			"key":   key,
			"value": value,
		}

		callKV("/update", "PUT", body)
	}
}
