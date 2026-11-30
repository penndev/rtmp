package fmp4

import (
	"encoding/binary"
	"encoding/hex"
	"os"
	"os/exec"
	"testing"

	"github.com/penndev/rtmp/codec/flv"
)

func TestAVCSize(t *testing.T) {
	// High profile, 640x360, from an ffmpeg libx264 FLV sequence header.
	config, err := hex.DecodeString("0164001effe100196764001eacb405017fcb80880000030008000003019478b17501000468ef0fcbfdf8f800")
	if err != nil {
		t.Fatal(err)
	}
	init, err := VideoInit("avc1", config)
	if err != nil {
		t.Fatal(err)
	}
	gotW, gotH := entrySize(t, init, "avc1")
	if gotW != 640 || gotH != 360 {
		t.Fatalf("sample entry %dx%d", gotW, gotH)
	}
}

func TestHEVCSize(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	in := t.TempDir() + "/in.flv"
	cmd := exec.Command("ffmpeg", "-hide_banner", "-loglevel", "error",
		"-f", "lavfi", "-i", "testsrc=size=160x120:rate=10",
		"-t", "1", "-c:v", "libx265", "-preset", "ultrafast", "-pix_fmt", "yuv420p",
		"-x265-params", "log-level=error", "-an", "-f", "flv", in)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("ffmpeg: %v %s", err, out)
	}
	f, err := os.Open(in)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var config []byte
	err = flv.Reader(f, func(*flv.FLV) func(*flv.Tag) error {
		return func(tag *flv.Tag) error {
			if tag.TagType == flv.TAG_TYPE_VIDEO && tag.VideoPacketType == flv.VIDEO_PACKET_TYPE_SEQUENCE_START && config == nil {
				config = append([]byte(nil), tag.Data[5:]...)
			}
			return nil
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if config == nil {
		t.Fatal("no hevc sequence header")
	}
	init, err := VideoInit("hvc1", config)
	if err != nil {
		t.Fatal(err)
	}
	gotW, gotH := entrySize(t, init, "hvc1")
	if gotW != 160 || gotH != 120 {
		t.Fatalf("sample entry %dx%d", gotW, gotH)
	}
}

func entrySize(t *testing.T, b []byte, want string) (uint16, uint16) {
	t.Helper()
	var walk func([]byte) (uint16, uint16, bool)
	walk = func(b []byte) (uint16, uint16, bool) {
		for len(b) >= 8 {
			n := int(binary.BigEndian.Uint32(b[:4]))
			if n < 8 || n > len(b) {
				return 0, 0, false
			}
			typ := string(b[4:8])
			body := b[8:n]
			if typ == want {
				return binary.BigEndian.Uint16(body[24:26]), binary.BigEndian.Uint16(body[26:28]), true
			}
			if typ == "moov" || typ == "trak" || typ == "mdia" || typ == "minf" || typ == "stbl" || typ == "stsd" {
				child := body
				if typ == "stsd" {
					child = body[8:]
				}
				if w, h, ok := walk(child); ok {
					return w, h, true
				}
			}
			b = b[n:]
		}
		return 0, 0, false
	}
	w, h, ok := walk(b)
	if !ok {
		t.Fatalf("no %s", want)
	}
	return w, h
}
