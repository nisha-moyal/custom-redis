package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strings"
	"time"

	store "github.com/nisha-moyal/custom-redis/store"
)

type Server struct {
	cache *store.LRUCache
}

func NewServer(filename string) (*Server, error) {
	persist, err := store.NewAOF(filename)
	if err != nil {
		return nil, err
	}

	// initialize cache with capacity 5
	cache := store.NewLRUCache(5, persist)

	// Replay the Append only file to restore the cache state
	if err := replayAOFPersistentStorage(filename, cache); err != nil {
		return nil, err
	}

	// start active cache cleaning
	go cache.ActiveCacheExpiration()

	return &Server{
		cache: cache,
	}, nil
}

func replayAOFPersistentStorage(filename string, cache *store.LRUCache) error {
	// open file
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("Could not open persistent AOF: %w", err)
	}

	defer file.Close()

	// Read the file content line by line
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		// check if the line contains "SET key value" write operation
		if strings.HasPrefix(line, "SET") {
			parts := strings.SplitN(line, " ",3)
			if len(parts) == 3 {
				// sets the key-value pair with ttl of 1 hour
				cache.Set(parts[1], parts[2], 1*time.Hour, true)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("Error while reading persistent AOF %w", err)
	}

	return nil
}

func (s *Server) HandleConnection(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)

	// Continuously read and process commands from client
	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			if err != io.EOF {
				log.Println(err)
			}
			return
		}

		message = strings.TrimSpace(message)
		tokens := strings.SplitN(message, " ", 3)
		
		// Ensure there are at least two tokens (command and key)
		if len(tokens) < 2 {
			conn.Write([]byte("Invalid command\n"))
			continue
		}

		cmd := strings.ToUpper(tokens[0])

		switch cmd {
			case "SET":
				if len(tokens) < 3 {
					conn.Write([]byte("Usage: SET key value\n"))
					continue
				}

				s.cache.Set(tokens[1], tokens[2], 1*time.Hour, false)
				conn.Write([]byte("OK\n"))
			case "GET":
				key := tokens[1]
				if item, exists := s.cache.Get(key); !exists {
					conn.Write([]byte("nil\n"))
				} else {
					conn.Write([]byte(item + "\n"))
				}
			default:
				conn.Write([]byte("Unknown Command\n"))
		}

	}
}

func (s *Server) start(address string) {
	// Set up the server to listen on the specified TCP port
	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatal(err)
	}

	// Ensure the listener is closed when the function exists
	defer listener.Close()

	fmt.Println("Redis cache server is running on port: ", address)

	// Accept incoming client connections continuously
	for {
		conn, err := listener.Accept()
		if err != nil {
			// skip any error accepting connecting
			log.Println(err)
			continue
		}

		// Handle the connection concurrently by spawning a goroutine
		go s.HandleConnection(conn)
	}
}

func main() {
	// persistent append only filename
	filename := "cache.aof"

	server, err := NewServer(filename)
	if err != nil {
		log.Fatalf("Error initializing Redis server %v", err)
	}

	// Start the server at port 6379
	server.start(":6379")
}
