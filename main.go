package main

import (
	"flag"
	"log/slog"
	"net"
	"os"
	"strconv"

	"github.com/heykartikey/memstore/command"
	"github.com/heykartikey/memstore/store"
)

var db = store.NewStore()

func parseLogLevel(s string) slog.Level {
	switch s {
	case "debug":
		return slog.LevelDebug
	case "info", "":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func init() {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: parseLogLevel(os.Getenv("LOG_LEVEL")),
	})

	slog.SetDefault(slog.New(handler))
}

func main() {
	var port int

	flag.IntVar(&port, "port", 8080, "Port to run the server on")
	flag.Parse()

	listener, err := net.Listen("tcp", ":"+strconv.Itoa(port))
	if err != nil {
		panic(err)
	}
	defer listener.Close()

	slog.Info("Server Started", "port", strconv.Itoa(port))

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}

		go func() {
			defer conn.Close()

			slog.Debug("New connection", "addr", conn.RemoteAddr().String())

			buffer := make([]byte, 1024)
			for {
				n, err := conn.Read(buffer)
				if err != nil {
					slog.Debug("Connection closed", "addr", conn.RemoteAddr().String())
					return
				}

				data := string(buffer[:n])
				slog.Debug("Command given", "addr", conn.RemoteAddr().String(), "cmd", data)
				result := command.ExecuteCommand(data, db)
				slog.Debug("Result", "addr", conn.RemoteAddr().String(), "cmd", data, "res", result.String())

				conn.Write([]byte(result.String() + "\n"))
			}
		}()
	}
}
