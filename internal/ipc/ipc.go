package ipc

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/killedjun/focus-timer/internal/store"
)

const Timeout = 300 * time.Millisecond

type Request struct {
	Action string `json:"action"`
}

type Response struct {
	PID     int    `json:"pid"`
	Running bool   `json:"running"`
	Total   int    `json:"total"`
	Error   string `json:"error,omitempty"`
}

func PortPath() (string, error) {
	path, err := store.Path()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(path), "agent.port"), nil
}

func readLine(r io.Reader, value any) error {
	line, err := bufio.NewReader(io.LimitReader(r, 4097)).ReadString('\n')
	if err != nil {
		return err
	}
	if len(line) > 4096 {
		return errors.New("IPC message too large")
	}
	return json.Unmarshal([]byte(line), value)
}

func Call(path, action string) (Response, error) {
	var response Response
	b, err := os.ReadFile(path)
	if err != nil {
		return response, err
	}
	port, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil || port < 1 || port > 65535 {
		return response, errors.New("invalid agent.port")
	}
	deadline := time.Now().Add(Timeout)
	conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), Timeout)
	if err != nil {
		return response, err
	}
	defer conn.Close()
	if err := conn.SetDeadline(deadline); err != nil {
		return response, err
	}
	if err := json.NewEncoder(conn).Encode(Request{Action: action}); err != nil {
		return response, err
	}
	if err := readLine(conn, &response); err != nil {
		return response, err
	}
	if response.Error != "" {
		return response, errors.New(response.Error)
	}
	return response, nil
}

type Server struct {
	Listener net.Listener
	path     string
	savePath string
	mu       sync.Mutex
	running  bool
}

func Listen(path, savePath string) (*Server, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	port := listener.Addr().(*net.TCPAddr).Port
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		listener.Close()
		return nil, err
	}
	if err := os.WriteFile(path, []byte(strconv.Itoa(port)+"\n"), 0600); err != nil {
		listener.Close()
		return nil, fmt.Errorf("write agent.port: %w", err)
	}
	return &Server{Listener: listener, path: path, savePath: savePath}, nil
}

func (s *Server) Close() error {
	return s.Listener.Close()
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(Timeout)); err != nil {
		return
	}
	var request Request
	response := Response{PID: os.Getpid()}
	if err := readLine(conn, &request); err != nil {
		response.Error = "invalid JSON line request"
	} else {
		s.mu.Lock()
		switch request.Action {
		case "status":
		case "pause":
			s.running = false
		case "resume":
			s.running = true
		default:
			response.Error = "unsupported action"
		}
		response.Running = s.running
		s.mu.Unlock()
		if saves, err := store.Load(s.savePath); err != nil {
			response.Error = err.Error()
		} else {
			response.Total = saves.Total
		}
	}
	_ = json.NewEncoder(conn).Encode(response)
}

func (s *Server) Serve() error {
	for {
		conn, err := s.Listener.Accept()
		if errors.Is(err, net.ErrClosed) {
			return nil
		}
		if err != nil {
			return err
		}
		// A connection has a short deadline and exactly one request/response.
		s.handle(conn)
	}
}
