package rtsp

import (
	"bytes"
	"testing"
)

func BenchmarkParseRTP(b *testing.B) {
	pkt := make([]byte, 1200)
	pkt[0] = 0x80
	pkt[1] = 0x60
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ParseRTP(pkt)
	}
}

func BenchmarkRTPPackSerialize(b *testing.B) {
	pack := &RTPPack{
		Type:    RTP_TYPE_VIDEO,
		Channel: 0,
		Buffer:  bytes.NewBuffer(make([]byte, 1200)),
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf := bytes.NewBuffer(nil)
		pack.SerializeToRecord(buf)
	}
}

func BenchmarkRTPPackDeserialize(b *testing.B) {
	pack := &RTPPack{
		Type:    RTP_TYPE_VIDEO,
		Channel: 0,
		Buffer:  bytes.NewBuffer(make([]byte, 1200)),
	}
	buf := bytes.NewBuffer(nil)
	pack.SerializeToRecord(buf)
	data := buf.Bytes()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		DerializeFromRecord(data)
	}
}
