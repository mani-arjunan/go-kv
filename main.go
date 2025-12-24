package main

import (
	"encoding/json"
	"fmt"
	"kv-db/log"
	"net/http"
	"sync"

	"github.com/google/uuid"
)

type KeyValue struct {
	mu   sync.Mutex
	data map[string]any
}

type Request struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

var kv KeyValue
var globalLog log.Log

func handleKVSet(res http.ResponseWriter, req *http.Request) {
	method := req.Method
	if method != "POST" {
		res.WriteHeader(http.StatusNotFound)
		return
	}
	defer req.Body.Close()

	globalLog.Print("Request received for SET from %s", req.RemoteAddr)
	var requestData Request

	json.NewDecoder(req.Body).Decode(&requestData)

	if requestData.Value == "" {
		globalLog.Print("422, body => %#v", requestData)
		res.WriteHeader(http.StatusUnprocessableEntity)
		res.Write([]byte("key is required and value should always be of string"))
		return
	}

	key := requestData.Key
	valueFromRequest := requestData.Value
	ch := make(chan bool, 1)

	if kv.data == nil {
		kv.data = map[string]any{}
	}

	value := kv.data[key]

	if value != nil {
		globalLog.Print("Already a value is set for this key -> %s", key)
		res.WriteHeader(http.StatusBadRequest)
		res.Write([]byte("Duplicate Key!"))
		return
	}

	go func(ch chan bool) {
		kv.mu.Lock()
		kv.data[key] = valueFromRequest
		ch <- true
		defer kv.mu.Unlock()
	}(ch)

	isCompleted := <-ch

	if isCompleted {
		globalLog.Print("key -> %s successfully written.", key)
		res.WriteHeader(http.StatusCreated)
		res.Write([]byte("Success!"))
	}
}

func handleKVGet(res http.ResponseWriter, req *http.Request) {
	queryMap := req.URL.Query()
	method := req.Method

	if method != "GET" {
		res.WriteHeader(http.StatusNotFound)
		return
	}

	globalLog.Print("Request received for GET from %s", req.RemoteAddr)
	key := queryMap.Get("key")

	if key == "" {
		res.WriteHeader(http.StatusUnprocessableEntity)
		res.Write([]byte("'Key' query param is mandatory."))
		return
	}

	value := kv.data[key]

	if value == nil {
		res.WriteHeader(http.StatusNotFound)
		res.Write([]byte("Key not Found"))
		globalLog.Print("Key => %s, not found", key)
		return
	}

	res.WriteHeader(http.StatusOK)
	res.Write([]byte(value.(string)))
}

func handleKVUpdate(res http.ResponseWriter, req *http.Request) {
	method := req.Method
	if method != "PUT" {
		res.WriteHeader(http.StatusNotFound)
		return
	}
	defer req.Body.Close()

	globalLog.Print("Request received for UPDATE from %s", req.RemoteAddr)
	var requestData Request

	json.NewDecoder(req.Body).Decode(&requestData)

	if requestData.Value == "" {
		globalLog.Print("422, body => %#v", requestData)
		res.WriteHeader(http.StatusUnprocessableEntity)
		res.Write([]byte("key is required and value should always be of string"))
		return
	}

	key := requestData.Key
	valueFromRequest := requestData.Value
	ch := make(chan bool, 1)

	if kv.data == nil {
		kv.data = map[string]any{}
	}

	value := kv.data[key]

	if value == nil {
		globalLog.Print("No value for this key -> %s", key)
		res.WriteHeader(http.StatusNotFound)
		res.Write([]byte("Key not found!!"))
		return
	}

	go func(ch chan bool) {
		kv.mu.Lock()
		kv.data[key] = valueFromRequest
		ch <- true
		defer kv.mu.Unlock()
	}(ch)

	isCompleted := <-ch

	if isCompleted {
		globalLog.Print("key -> %s successfully Updated.", key)
		res.WriteHeader(http.StatusCreated)
		res.Write([]byte("Success!"))
	}
}

func main() {
	id, _ := uuid.NewV7()

	globalLog = log.Log{}
	globalLog.Init(id)

	http.HandleFunc("/set", handleKVSet)
	http.HandleFunc("/get", handleKVGet)
	http.HandleFunc("/update", handleKVUpdate)

	fmt.Println("KV DB Started on port 6969")

	http.ListenAndServe(":6969", nil)
}
