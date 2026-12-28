package rtsp

import (
	"bytes"
	"testing"
)

func TestParseRTP(t *testing.T) {
	// Minimal valid RTP packet (12-byte header + payload)
	pkt := []byte{
		0x80, 0x60, // V=2, PT=96
		0x00, 0x01, // Seq=1
		0x00, 0x00, 0x00, 0x64, // TS=100
		0x00, 0x00, 0x00, 0x01, // SSRC=1
		0xAA, 0xBB, 0xCC, // payload
	}

	info := ParseRTP(pkt)
	if info == nil {
		t.Fatal("ParseRTP returned nil")
	}
	if info.Version != 2 {
		t.Errorf("Version: got %d, want 2", info.Version)
	}
	if info.PayloadType != 96 {
		t.Errorf("PayloadType: got %d, want 96", info.PayloadType)
	}
	if info.SequenceNumber != 1 {
		t.Errorf("Seq: got %d, want 1", info.SequenceNumber)
	}
	if info.Timestamp != 100 {
		t.Errorf("TS: got %d, want 100", info.Timestamp)
	}
	if len(info.Payload) != 3 {
		t.Errorf("Payload len: got %d, want 3", len(info.Payload))
	}
}

func TestParseRTPTooShort(t *testing.T) {
	pkt := []byte{0x80, 0x60, 0x00}
	if ParseRTP(pkt) != nil {
		t.Error("expected nil for short packet")
	}
}

func TestGetRTPTimestamp(t *testing.T) {
	pkt := []byte{
		0x80, 0x60,
		0x00, 0x01,
		0x00, 0x00, 0x01, 0x00, // TS=256
		0x00, 0x00, 0x00, 0x01,
	}
	ts, err := GetRTPTimestamp(pkt)
	if err != nil {
		t.Fatal(err)
	}
	if ts != 256 {
		t.Errorf("got %d, want 256", ts)
	}
}

func TestRTPPackSerializeDeserialize(t *testing.T) {
	pack := &RTPPack{
		Type:    RTP_TYPE_VIDEO,
		Channel: 0,
		Buffer:  bytes.NewBuffer([]byte{0x80, 0x60, 0x00, 0x01}),
	}

	buf := bytes.NewBuffer(nil)
	pack.SerializeToRecord(buf)

	data := buf.Bytes()
	got, consumed, err := DerializeFromRecord(data)
	if err != nil {
		t.Fatal(err)
	}
	if consumed != len(data) {
		t.Errorf("consumed %d, want %d", consumed, len(data))
	}
	if got.Type != RTP_TYPE_VIDEO {
		t.Errorf("type: got %d", got.Type)
	}
	if got.Channel != 0 {
		t.Errorf("channel: got %d", got.Channel)
	}
}

func TestMockUserProvider(t *testing.T) {
	p := NewMockUserProvider()

	// Default admin exists
	pwd, err := p.GetPassword("admin")
	if err != nil {
		t.Fatal(err)
	}
	if pwd != "admin" {
		t.Errorf("got %q, want admin", pwd)
	}

	// Add new user
	p.AddUser("test", "secret")
	pwd, err = p.GetPassword("test")
	if err != nil {
		t.Fatal(err)
	}
	if pwd != "secret" {
		t.Errorf("got %q, want secret", pwd)
	}

	// Remove user
	p.RemoveUser("test")
	_, err = p.GetPassword("test")
	if err == nil {
		t.Error("expected error for removed user")
	}
}
