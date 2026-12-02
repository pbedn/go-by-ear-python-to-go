package gcdesign

import "testing"

var sink []byte

func TestHeader(t *testing.T) {
	record := make([]byte, 1<<20)
	record[0] = 42
	view := record[:16]
	owned := append([]byte(nil), view...)
	record[0] = 7
	if view[0] != 7 || owned[0] != 42 {
		t.Fatal("unexpected aliasing")
	}
}

func BenchmarkAllocate(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		buf := make([]byte, 4096)
		buf[0] = byte(i)
		sink = buf
	}
}

func BenchmarkReuse(b *testing.B) {
	b.ReportAllocs()
	buf := make([]byte, 4096)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf[0] = byte(i)
		sink = buf
	}
}
