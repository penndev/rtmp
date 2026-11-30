package fmp4

import (
	"encoding/binary"
	"errors"

	"github.com/penndev/rtmp/codec/h264"
	"github.com/penndev/rtmp/codec/h265"
)

// ISO/IEC 14496-12 fragmented MP4, one track per file (track_ID 1).

type Sample struct {
	Duration uint32
	CTS      int32
	Key      bool
	Data     []byte
}

func box(typ string, payload ...[]byte) []byte {
	size := 8
	for _, p := range payload {
		size += len(p)
	}
	b := binary.BigEndian.AppendUint32(make([]byte, 0, size), uint32(size))
	b = append(b, typ...)
	for _, p := range payload {
		b = append(b, p...)
	}
	return b
}

func fullBox(typ string, version byte, flags uint32, payload ...[]byte) []byte {
	head := binary.BigEndian.AppendUint32(nil, uint32(version)<<24|flags)
	return box(typ, append([][]byte{head}, payload...)...)
}

func u16(v uint16) []byte { return binary.BigEndian.AppendUint16(nil, v) }
func u32(v uint32) []byte { return binary.BigEndian.AppendUint32(nil, v) }

var matrix = []byte{
	0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 0x40, 0, 0, 0,
}

func initSegment(handler string, timescale uint32, width, height uint16, entry []byte) []byte {
	audio := handler == "soun"
	var volume uint16
	mediaHeader := fullBox("vmhd", 0, 1, make([]byte, 8))
	if audio {
		volume = 0x0100
		mediaHeader = fullBox("smhd", 0, 0, make([]byte, 4))
	}
	mvhd := fullBox("mvhd", 0, 0,
		make([]byte, 8), u32(1000), u32(0), u32(0x00010000), u16(0x0100), make([]byte, 10),
		matrix, make([]byte, 24), u32(2))
	tkhd := fullBox("tkhd", 0, 3,
		make([]byte, 8), u32(1), make([]byte, 4), u32(0), make([]byte, 12), u16(volume), make([]byte, 2),
		matrix, u32(uint32(width)<<16), u32(uint32(height)<<16))
	mdhd := fullBox("mdhd", 0, 0, make([]byte, 8), u32(timescale), u32(0), u16(0x55c4), u16(0))
	hdlr := fullBox("hdlr", 0, 0, u32(0), []byte(handler), make([]byte, 12), []byte("handler\x00"))
	dinf := box("dinf", fullBox("dref", 0, 0, u32(1), fullBox("url ", 0, 1)))
	stbl := box("stbl",
		fullBox("stsd", 0, 0, u32(1), entry),
		fullBox("stts", 0, 0, u32(0)),
		fullBox("stsc", 0, 0, u32(0)),
		fullBox("stsz", 0, 0, u32(0), u32(0)),
		fullBox("stco", 0, 0, u32(0)))
	trak := box("trak", tkhd, box("mdia", mdhd, hdlr, box("minf", mediaHeader, dinf, stbl)))
	mvex := box("mvex", fullBox("trex", 0, 0, u32(1), u32(1), u32(0), u32(0), u32(0)))
	ftyp := box("ftyp", []byte("iso5"), u32(512), []byte("iso5iso6mp41"))
	return append(ftyp, box("moov", mvhd, trak, mvex)...)
}

// VideoInit takes fourcc "avc1" or "hvc1" and the raw avcC / hvcC record.
// Chrome rejects a sample entry with width or height 0, so the display size comes from the SPS.
func VideoInit(fourcc string, config []byte) ([]byte, error) {
	configBox := "avcC"
	var width, height uint16
	if fourcc == "hvc1" {
		configBox = "hvcC"
		rec, err := h265.FormatHEVCDecoderConfigurationRecord(config)
		if err != nil {
			return nil, err
		}
		if len(rec.SequenceParameterSet) > 0 {
			width, height, err = rec.SequenceParameterSet[0].FrameSize()
			if err != nil {
				return nil, err
			}
		}
	} else {
		rec, err := h264.FormatAVCDecoderConfigurationRecord(config)
		if err != nil {
			return nil, err
		}
		if len(rec.SequenceParameterSet) > 0 {
			width, height, err = rec.SequenceParameterSet[0].FrameSize()
			if err != nil {
				return nil, err
			}
		}
	}
	if width == 0 || height == 0 {
		return nil, errors.New("fmp4: sps has no display size")
	}
	entry := box(fourcc,
		make([]byte, 6), u16(1), make([]byte, 16), u16(width), u16(height),
		u32(0x00480000), u32(0x00480000), u32(0), u16(1), make([]byte, 32), u16(0x0018), u16(0xffff),
		box(configBox, config))
	return initSegment("vide", 1000, width, height, entry), nil
}

var aacRates = []uint32{96000, 88200, 64000, 48000, 44100, 32000, 24000, 22050, 16000, 12000, 11025, 8000, 7350}

// AudioInit uses the AAC sample rate as the track timescale, so every frame lasts 1024 ticks.
func AudioInit(asc []byte) ([]byte, uint32, error) {
	if len(asc) < 2 {
		return nil, 0, errors.New("fmp4: AudioSpecificConfig too short")
	}
	idx := int((asc[0]&0x07)<<1 | asc[1]>>7)
	if idx >= len(aacRates) {
		return nil, 0, errors.New("fmp4: unsupported AAC sampling frequency index")
	}
	rate := aacRates[idx]
	channels := uint16(asc[1]>>3) & 0x0f

	dsi := append([]byte{0x05, byte(len(asc))}, asc...)
	dcd := append([]byte{0x04, byte(13 + len(dsi)), 0x40, 0x15, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, dsi...)
	es := append([]byte{0x03, byte(3 + len(dcd) + 3), 0, 1, 0}, dcd...)
	es = append(es, 0x06, 0x01, 0x02)
	entry := box("mp4a",
		make([]byte, 6), u16(1), make([]byte, 8), u16(channels), u16(16), u16(0), u16(0), u32(rate<<16),
		fullBox("esds", 0, 0, es))
	return initSegment("soun", rate, 0, 0, entry), rate, nil
}

// Segment builds moof+mdat. baseTime is in the track timescale.
func Segment(seq uint32, baseTime uint64, samples []Sample) []byte {
	moof := func(dataOffset uint32) []byte {
		trun := u32(uint32(len(samples)))
		trun = binary.BigEndian.AppendUint32(trun, dataOffset)
		for _, s := range samples {
			flags := uint32(0x01010000)
			if s.Key {
				flags = 0x02000000
			}
			trun = binary.BigEndian.AppendUint32(trun, s.Duration)
			trun = binary.BigEndian.AppendUint32(trun, uint32(len(s.Data)))
			trun = binary.BigEndian.AppendUint32(trun, flags)
			trun = binary.BigEndian.AppendUint32(trun, uint32(s.CTS))
		}
		return box("moof",
			fullBox("mfhd", 0, 0, u32(seq)),
			box("traf",
				fullBox("tfhd", 0, 0x020000, u32(1)),
				fullBox("tfdt", 1, 0, binary.BigEndian.AppendUint64(nil, baseTime)),
				fullBox("trun", 1, 0x000f01, trun)))
	}
	// the data offset field has a fixed size, so the first pass only measures moof
	m := moof(0)
	m = moof(uint32(len(m) + 8))
	data := make([][]byte, len(samples))
	for i, s := range samples {
		data[i] = s.Data
	}
	return append(m, box("mdat", data...)...)
}
