package protocol

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
)

type KiroEvent struct {
	Type     string    `json:"type,omitempty"`
	Text     string    `json:"text,omitempty"`
	Thinking string    `json:"thinking,omitempty"`
	ToolCall *ToolCall `json:"tool_call,omitempty"`
	Usage    *Usage    `json:"usage,omitempty"`
	Done     bool      `json:"done,omitempty"`
	Error    string    `json:"error,omitempty"`
}

// ReadKiroEventStream parses AWS event-stream framing. An event-stream message
// is: total length, headers length, prelude CRC, headers, payload, message CRC.
// Header values are intentionally opaque; only the JSON payload is consumed.
func ReadKiroEventStream(r io.Reader, maxFrame uint32, visit func(KiroEvent) error) error {
	if maxFrame == 0 {
		maxFrame = 4 << 20
	}
	if maxFrame < 16 {
		return fmt.Errorf("event frame limit is too small")
	}
	for {
		prelude := make([]byte, 12)
		if _, err := io.ReadFull(r, prelude); err == io.EOF {
			return nil
		} else if err != nil {
			return err
		}
		total := binary.BigEndian.Uint32(prelude[0:4])
		headers := binary.BigEndian.Uint32(prelude[4:8])
		if total < 16 || total > maxFrame || headers > total-16 {
			return fmt.Errorf("invalid event frame lengths")
		}
		if want, got := binary.BigEndian.Uint32(prelude[8:12]), crc32.ChecksumIEEE(prelude[:8]); want != got {
			return fmt.Errorf("invalid event prelude CRC")
		}
		rest := make([]byte, int(total)-12)
		if _, err := io.ReadFull(r, rest); err != nil {
			return err
		}
		if want, got := binary.BigEndian.Uint32(rest[len(rest)-4:]), crc32.ChecksumIEEE(append(prelude, rest[:len(rest)-4]...)); want != got {
			return fmt.Errorf("invalid event message CRC")
		}
		payloadLen := int(total) - 12 - int(headers) - 4
		payloadStart := int(headers)
		payload := rest[payloadStart : payloadStart+payloadLen]
		var event KiroEvent
		if err := json.Unmarshal(payload, &event); err != nil {
			return fmt.Errorf("invalid Kiro event: %w", err)
		}
		if err := visit(event); err != nil {
			return err
		}
	}
}
