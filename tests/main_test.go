// Package tests runs the scenarios in features/*.feature against both services,
// started as real programs.
package tests

import (
	"crypto/rand"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Set by run, before any test starts.
var (
	authURL    string
	todoURL    string
	realValkey string // empty means there is no Valkey to test with
)

// closedAddr is an address where nothing listens.
const closedAddr = "127.0.0.1:1"

func TestMain(m *testing.M) {
	code, err := run(m)
	if err != nil {
		log.Print(err)
		code = 1
	}
	os.Exit(code)
}

// run is separate from TestMain so that its deferred clean-up happens before
// os.Exit.
func run(m *testing.M) (code int, err error) {
	dir, err := os.MkdirTemp("", "todo-e2e-")
	if err != nil {
		return 0, err
	}
	defer func() {
		if err := os.RemoveAll(dir); err != nil {
			log.Printf("could not remove %s: %v", dir, err)
		}
	}()

	realValkey = os.Getenv("E2E_VALKEY_ADDR")
	valkey := realValkey
	if valkey == "" {
		valkey = closedAddr
	}
	secret := rand.Text() + rand.Text()

	authAddr, todoAddr, err := freeAddrs()
	if err != nil {
		return 0, err
	}
	authURL, todoURL = "http://"+authAddr, "http://"+todoAddr

	services := []struct {
		name, url string
		env       []string
	}{
		{"auth", authURL, []string{"AUTH_ADDR=" + authAddr, "AUTH_DB=" + filepath.Join(dir, "auth.db")}},
		{"todo", todoURL, []string{"TODO_ADDR=" + todoAddr, "TODO_DB=" + filepath.Join(dir, "todos.db"), "VALKEY_ADDR=" + valkey}},
	}
	for _, s := range services {
		stop, startErr := start(dir, s.name, s.url, append(s.env, "JWT_SECRET="+secret))
		if startErr != nil {
			return 0, fmt.Errorf("start %s: %w", s.name, startErr)
		}
		// Deferred calls run last first, so the process stops and then its log
		// is printed.
		defer func() {
			stop()
			if code != 0 || err != nil {
				printLog(dir, s.name)
			}
		}()
	}

	return m.Run(), nil
}

// freeAddrs returns two different local addresses that are free right now.
func freeAddrs() (string, string, error) {
	var addrs [2]string
	for i := range addrs {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return "", "", err
		}
		// Closed only when both are chosen, so they cannot be the same.
		defer l.Close()
		addrs[i] = l.Addr().String()
	}
	return addrs[0], addrs[1], nil
}

// start builds services/<name> into dir, runs it and waits until it answers.
// stop ends the process.
func start(dir, name, url string, env []string) (stop func(), err error) {
	program := filepath.Join(dir, "e2e-"+name+".exe")
	build := exec.Command("go", "build", "-o", program, "./cmd/"+name)
	build.Dir = filepath.Join("..", "services", name)
	if out, err := build.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("build: %w\n%s", err, out)
	}

	logFile, err := os.Create(filepath.Join(dir, name+".log"))
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(program)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdout, cmd.Stderr = logFile, logFile
	if err := cmd.Start(); err != nil {
		logFile.Close()
		return nil, err
	}

	exited := make(chan struct{})
	go func() {
		cmd.Wait()
		close(exited)
	}()
	stop = func() {
		cmd.Process.Kill()
		<-exited
		logFile.Close()
	}

	client := &http.Client{Timeout: 2 * time.Second}
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); {
		select {
		case <-exited:
			stop()
			printLog(dir, name)
			return nil, fmt.Errorf("the service stopped before it was ready")
		case <-time.After(50 * time.Millisecond):
		}
		// Any answer means ready. todo says 503 when there is no Valkey.
		if res, err := client.Get(url + "/health"); err == nil {
			res.Body.Close()
			return stop, nil
		}
	}
	stop()
	printLog(dir, name)
	return nil, fmt.Errorf("the service did not answer within 15 seconds")
}

func printLog(dir, name string) {
	content, err := os.ReadFile(filepath.Join(dir, name+".log"))
	if err != nil {
		log.Printf("could not read the %s log: %v", name, err)
		return
	}
	log.Printf("--- %s service log ---\n%s", name, content)
}
