package protocol

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"testing"
)

func kiroFrame(payload []byte, headers []byte) []byte {
	total := 12 + len(headers) + len(payload) + 4
	frame := make([]byte, total)
	binary.BigEndian.PutUint32(frame[0:4], uint32(total))
	binary.BigEndian.PutUint32(frame[4:8], uint32(len(headers)))
	binary.BigEndian.PutUint32(frame[8:12], crc32.ChecksumIEEE(frame[:8]))
	copy(frame[12:], headers)
	copy(frame[12+len(headers):], payload)
	binary.BigEndian.PutUint32(frame[total-4:], crc32.ChecksumIEEE(frame[:total-4]))
	return frame
}

func TestReadKiroEventStream(t *testing.T) {
	payload := []byte(`{"type":"text","text":"hi"}`)
	frame := kiroFrame(payload, nil)
	var got []KiroEvent
	if err := ReadKiroEventStream(bytes.NewReader(frame), 1024, func(e KiroEvent) error { got = append(got, e); return nil }); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Text != "hi" {
		t.Fatalf("%#v", got)
	}
}

func TestReadKiroEventStreamRejectsBadCRC(t *testing.T) {
	frame := kiroFrame([]byte(`{"type":"done","done":true}`), nil)
	frame[8] ^= 1
	if err := ReadKiroEventStream(bytes.NewReader(frame), 1024, func(KiroEvent) error { return nil }); err == nil {
		t.Fatal("bad prelude CRC accepted")
	}
	frame = kiroFrame([]byte(`{"type":"done","done":true}`), nil)
	frame[len(frame)-1] ^= 1
	if err := ReadKiroEventStream(bytes.NewReader(frame), 1024, func(KiroEvent) error { return nil }); err == nil {
		t.Fatal("bad message CRC accepted")
	}
}
