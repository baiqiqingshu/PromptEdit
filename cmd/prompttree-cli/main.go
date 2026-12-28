package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"unicode/utf8"

	"prompttree/internal/store"
	"prompttree/internal/windowctl"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "prompttree-cli:", err)
		os.Exit(1)
	}
}

func run() error {
	path := flag.String("file", "", "read a UTF-8 JSON request from this file instead of stdin")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("usage: prompttree-cli [-file request.json]")
	}

	var data []byte
	var err error
	if *path == "" {
		data, err = io.ReadAll(os.Stdin)
	} else {
		data, err = os.ReadFile(*path)
	}
	if err != nil {
		return err
	}
	data = bytes.TrimSpace(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf}))
	if !utf8.Valid(data) || !json.Valid(data) || data[0] != '{' {
		return fmt.Errorf("expected one UTF-8 JSON request object")
	}

	var q struct {
		Op  string          `json:"op"`
		ID  string          `json:"id"`
		PID json.RawMessage `json:"pid"`
	}
	if err := json.Unmarshal(data, &q); err != nil {
		return err
	}
	switch q.Op {
	case "windows", "focus", "open", "refresh":
		var pid uint32
		if q.PID != nil && (json.Unmarshal(q.PID, &pid) != nil || pid == 0) {
			return fmt.Errorf("pid 必须是正整数")
		}
		loc, err := store.ResolveLocation()
		if err != nil {
			return err
		}
		out, err := windowctl.Run(windowctl.Request{Op: q.Op, ID: q.ID, Dir: loc.Dir}, pid)
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(out)
	}

	response, err := store.Run(string(data))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(os.Stdout, response)
	return err
}
