package main

import (
	"encoding/base64"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gorilla/websocket"
)

func main() {
	dirPath := "../resources"
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		log.Fatalf("Trouble with directory : %v", err)
	}

	fileData := make(map[string][]byte)

	for _, ent := range entries {
		if ent.IsDir() {
			continue
		}

		fullPath := filepath.Join(dirPath, ent.Name())
		data, err := os.ReadFile(fullPath)
		if err != nil {
			log.Printf("Trouble with file %s: %v", fullPath, err)
			continue
		}

		fileData[ent.Name()] = data
	}

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		webSocketHandler(w, r, fileData)
	})

	http.ListenAndServe("localhost:8081", nil)
}

func webSocketHandler(w http.ResponseWriter, r *http.Request, fileData map[string][]byte) {
	var upgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}

	ws, err := upgrader.Upgrade(w, r, nil)

	if err != nil {
		panic(err)
	}

	for {
		for _, bytes := range fileData {
			base64Str := "data:image/png;base64," + base64.StdEncoding.EncodeToString(bytes)
			time.Sleep(time.Second * 1)
			ws.WriteMessage(websocket.TextMessage, []byte(base64Str))
		}
	}
}
