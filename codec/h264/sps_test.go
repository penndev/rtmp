package h264

import (
	"encoding/hex"
	"testing"
)

func TestSeqParameterSet(t *testing.T) {
	// High profile, 640x360, from an ffmpeg libx264 FLV sequence header.
	config, err := hex.DecodeString("0164001effe100196764001eacb405017fcb80880000030008000003019478b17501000468ef0fcbfdf8f800")
	if err != nil {
		t.Fatal(err)
	}
	rec, err := FormatAVCDecoderConfigurationRecord(config)
	if err != nil {
		t.Fatal(err)
	}
	if len(rec.SequenceParameterSet) != 1 {
		t.Fatalf("sps %d", len(rec.SequenceParameterSet))
	}
	s := rec.SequenceParameterSet[0]
	if s.ProfileIDC != 100 || s.LevelIDC != 30 || s.ChromaFormatIDC != 1 || !s.FrameMbsOnlyFlag {
		t.Fatalf("profile %d level %d chroma %d frameOnly %v", s.ProfileIDC, s.LevelIDC, s.ChromaFormatIDC, s.FrameMbsOnlyFlag)
	}
	w, h, err := s.FrameSize()
	if err != nil {
		t.Fatal(err)
	}
	if w != 640 || h != 360 {
		t.Fatalf("got %dx%d", w, h)
	}
	if !s.VuiParametersPresentFlag || !s.Vui.TimingInfoPresentFlag || s.Vui.TimeScale == 0 {
		t.Fatalf("vui present %v timing %v scale %d", s.VuiParametersPresentFlag, s.Vui.TimingInfoPresentFlag, s.Vui.TimeScale)
	}
}

func TestMinimalSeqParameterSet(t *testing.T) {
	s, err := parseSeqParameterSet([]byte{0x67, 0x42, 0x00, 0x1e, 0xfb, 0xc8})
	if err != nil {
		t.Fatal(err)
	}
	w, h, err := s.FrameSize()
	if err != nil {
		t.Fatal(err)
	}
	if s.ProfileIDC != 66 || w != 16 || h != 16 {
		t.Fatalf("profile %d %dx%d", s.ProfileIDC, w, h)
	}
}
