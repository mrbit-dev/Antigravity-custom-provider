package protocol

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type SSEFrame struct {
	Event string
	ID    string
	Data  []byte
}

func ReadSSE(r io.Reader, maxData int64, visit func(SSEFrame) error) error {
	if maxData <= 0 {
		maxData = 16 << 20
	}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 4096), 1<<20)
	var event, id string
	var data []string
	var total int64
	flush := func() error {
		if len(data) == 0 && event == "" && id == "" {
			return nil
		}
		frame := SSEFrame{Event: event, ID: id, Data: []byte(strings.Join(data, "\n"))}
		if err := visit(frame); err != nil {
			return err
		}
		event = ""
		id = ""
		data = nil
		return nil
	}
	for sc.Scan() {
		line := strings.TrimSuffix(sc.Text(), "\r")
		if line == "" {
			if err := flush(); err != nil {
				return err
			}
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue
		}
		key, val, ok := strings.Cut(line, ":")
		if ok {
			val = strings.TrimPrefix(val, " ")
		}
		switch key {
		case "event":
			event = val
		case "id":
			id = val
		case "data":
			total += int64(len(val))
			if total > maxData {
				return fmt.Errorf("SSE data exceeds limit")
			}
			data = append(data, val)
		}
	}
	if err := sc.Err(); err != nil {
		return err
	}
	return flush()
}

func WriteSSE(w io.Writer, event SSEFrame) error {
	var b bytes.Buffer
	if event.ID != "" {
		fmt.Fprintf(&b, "id: %s\n", event.ID)
	}
	if event.Event != "" {
		fmt.Fprintf(&b, "event: %s\n", event.Event)
	}
	for _, line := range strings.Split(string(event.Data), "\n") {
		fmt.Fprintf(&b, "data: %s\n", line)
	}
	b.WriteByte('\n')
	_, err := w.Write(b.Bytes())
	return err
}

func EventData(e StreamEvent) []byte { b, _ := json.Marshal(e); return b }
