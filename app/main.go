package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"strings"

	rediscore "github.com/codecrafters-io/redis-starter-go/redisCore"
)

// Ensures gofmt doesn't remove the "net" and "os" imports in stage 1 (feel free to remove this!)

func handleConnection(conn net.Conn) {
	remAddr := conn.RemoteAddr()
	defer log.Println("disconnected:", remAddr)
	defer conn.Close()
	log.Println("connection from:", remAddr)

	respParser := rediscore.NewParser(conn)
	storage := rediscore.NewStorage()

	for {
		value, err := respParser.Read()
		if err != nil {
			log.Println(err)
			return
		}
		log.Println(value)
		if value.Type == "array" {
			if len(value.Array) == 0 {
				continue
			}
			method := strings.ToLower(value.Array[0].Bulk)
			switch method {
			case "echo":
				conn.Write(rediscore.Echo(value.Array).Marshal())
			case "ping":
				conn.Write(rediscore.Ping().Marshal())
			case "get":
				conn.Write(rediscore.Get(value.Array, storage).Marshal())
			case "set":
				conn.Write(rediscore.Set(value.Array, storage).Marshal())
			default:
				conn.Write(rediscore.Value{Type: "error", Str: "uknown method"}.Marshal())
				continue
			}

		}
	}

}

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	l, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Error accepting connection: ", err.Error())
		os.Exit(1)
	}
	for {
		conn, err := l.Accept()

		if err != nil {
			fmt.Println("err: ", err)
			os.Exit(1)
		}
		go handleConnection(conn)
	}

}
