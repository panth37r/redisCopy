package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"strings"

	rediscore "github.com/panth37r/redisCopy/redisCore"
)

var storage = rediscore.NewStorage()
var list = rediscore.NewList()

func handleConnection(conn net.Conn) {
	remAddr := conn.RemoteAddr()
	defer log.Println("disconnected:", remAddr)
	defer conn.Close()
	log.Println("connection from:", remAddr)

	respParser := rediscore.NewParser(conn)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	for {
		value, err := respParser.Read()
		if err != nil {
			log.Println(err)
			return
		}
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
			case "rpush":
				conn.Write(rediscore.Rpush(value.Array, list).Marshal())
			case "lpush":
				conn.Write(rediscore.Lpush(value.Array, list).Marshal())
			case "lrange":
				conn.Write(rediscore.Lrange(value.Array, list).Marshal())
			case "llen":
				conn.Write(rediscore.Llen(value.Array, list).Marshal())
			case "lpop":
				if len(value.Array) == 2 {
					conn.Write(rediscore.Lpop(value.Array, list).Marshal())
				} else {
					conn.Write(rediscore.LpopN(value.Array, list).Marshal())
				}
			case "blpop":
				conn.Write(rediscore.BLpop(ctx, value.Array, list).Marshal())
			default:
				conn.Write(rediscore.Value{Type: "error", Str: "uknown method"}.Marshal())
				continue
			}

		}
	}

}

func main() {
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
