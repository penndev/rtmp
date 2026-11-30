package adapter

import (
	"fmt"
	"log"
	"math/bits"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/penndev/rtmp/codec/flv"
	"github.com/penndev/rtmp/codec/fmp4"
	"github.com/penndev/rtmp/codec/h265"
	"github.com/penndev/rtmp/rtmp/stream"
)

func AdapterFmp4(name string, sub stream.Subscriber) {
	defer sub.Close()
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		log.Println("fmp4: bad name", name)
		return
	}
	dir := fmt.Sprintf("runtime/%s", name)
	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Println(err)
		return
	}

	var videoCodec, audioCodec string
	var audioRate uint32
	var video, audio []fmp4.Sample
	var segStart, lastVideo, audioStart uint32
	var seq int
	live := &dashLive{}
	dashPlayMu.Lock()
	dashPlay[name] = live
	dashPlayMu.Unlock()
	closeSeg := func() {
		if len(video) == 0 {
			return
		}
		var dur uint32
		for _, s := range video {
			dur += s.Duration
		}
		data := fmp4.Segment(uint32(seq+1), uint64(segStart), video)
		if err := os.WriteFile(fmt.Sprintf("%s/video_%d.m4s", dir, seq), data, 0644); err != nil {
			log.Println(err)
			return
		}
		if audioCodec != "" {
			// an empty segment keeps $Number$ in step with video
			if len(audio) == 0 {
				audioStart = segStart
			}
			data := fmp4.Segment(uint32(seq+1), uint64(audioStart)*uint64(audioRate)/1000, audio)
			if err := os.WriteFile(fmt.Sprintf("%s/audio_%d.m4s", dir, seq), data, 0644); err != nil {
				log.Println(err)
				return
			}
		}
		dashPlayMu.Lock()
		if len(live.segments) == 0 {
			// media time t is available at availabilityStart + t
			live.availabilityStart = time.Now().Add(-time.Duration(segStart+dur) * time.Millisecond)
		}
		live.videoCodec, live.audioCodec, live.audioRate = videoCodec, audioCodec, audioRate
		live.segments = append(live.segments, dashSegment{number: seq, start: segStart, duration: dur})
		if len(live.segments) > liveSegments {
			live.segments = slices.Clone(live.segments[len(live.segments)-liveSegments:])
		}
		dashPlayMu.Unlock()
		video, audio = nil, nil
		seq++
	}
	defer func() {
		if n := len(video); n > 1 {
			video[n-1].Duration = video[n-2].Duration
		}
		closeSeg()
		dashPlayMu.Lock()
		if dashPlay[name] == live {
			live.endList = true
		}
		dashPlayMu.Unlock()
	}()

	for m := range sub.Chan() {
		msg, ok := m.(flv.TagReader)
		if !ok || msg == nil {
			continue
		}
		tag, err := flv.FormatTag(msg.Type(), msg.Timestamp(), msg.Data(), nil)
		if err != nil {
			log.Println(err)
			continue
		}
		switch tag.TagType {
		case flv.TAG_TYPE_AUDIO:
			if tag.SoundFormat != flv.SOUND_FORMAT_AAC || len(msg.Data()) < 2 {
				continue
			}
			if tag.AACPacketType == flv.AAC_PACKET_TYPE_SEQUENCE_HEADER {
				asc := msg.Data()[2:]
				data, rate, err := fmp4.AudioInit(asc)
				if err != nil {
					log.Println(err)
					continue
				}
				if err := os.WriteFile(dir+"/audio_init.mp4", data, 0644); err != nil {
					log.Println(err)
					return
				}
				audioCodec = fmt.Sprintf("mp4a.40.%d", asc[0]>>3)
				audioRate = rate
				continue
			}
			// audio before the first video keyframe has no segment to go into
			if audioCodec == "" || len(video) == 0 {
				continue
			}
			if len(audio) == 0 {
				audioStart = tag.Timestamp
			}
			audio = append(audio, fmp4.Sample{Duration: 1024, Key: true, Data: append([]byte(nil), msg.Data()[2:]...)})
		case flv.TAG_TYPE_VIDEO:
			if tag.FrameType == flv.FRAME_TYPE_VIDEO_INFO_COMMAND || len(msg.Data()) < 5 {
				continue
			}
			if tag.IsExVideoHeader && tag.FourCC != flv.FOURCC_AVC && tag.FourCC != flv.FOURCC_HEVC {
				continue
			}
			sequence := tag.CodecID == flv.CODEC_ID_AVC && tag.AVCPacketType == flv.AVC_PACKET_TYPE_SEQUENCE_HEADER
			if tag.IsExVideoHeader {
				sequence = tag.VideoPacketType == flv.VIDEO_PACKET_TYPE_SEQUENCE_START
			}
			if sequence {
				fourcc := "avc1"
				rec := tag.AVCDecoderConfigurationRecord
				videoCodec = fmt.Sprintf("avc1.%02x%02x%02x", rec.AVCProfileIndication, rec.ProfileCompatibility, rec.AVCLevelIndication)
				if tag.FourCC == flv.FOURCC_HEVC {
					fourcc = "hvc1"
					videoCodec = hevcCodec(tag.HEVCDecoderConfigurationRecord)
				}
				init, err := fmp4.VideoInit(fourcc, msg.Data()[5:])
				if err != nil {
					log.Println(err)
					return
				}
				if err := os.WriteFile(dir+"/video_init.mp4", init, 0644); err != nil {
					log.Println(err)
					return
				}
				continue
			}
			coded := tag.CodecID == flv.CODEC_ID_AVC && tag.AVCPacketType == flv.AVC_PACKET_TYPE_NALU
			if tag.IsExVideoHeader {
				coded = tag.VideoPacketType == flv.VIDEO_PACKET_TYPE_CODED_FRAMES || tag.VideoPacketType == flv.VIDEO_PACKET_TYPE_CODED_FRAMES_X
			}
			key := tag.FrameType == flv.FRAME_TYPE_KEY
			if !coded || videoCodec == "" || (len(video) == 0 && !key) {
				continue
			}
			body := msg.Data()[5:]
			if tag.IsExVideoHeader && tag.VideoPacketType == flv.VIDEO_PACKET_TYPE_CODED_FRAMES {
				if len(body) < 3 {
					continue
				}
				body = body[3:]
			}
			if n := len(video); n > 0 {
				video[n-1].Duration = tag.Timestamp - lastVideo
			}
			if key && len(video) > 0 && tag.Timestamp-segStart >= liveItemDuration {
				closeSeg()
			}
			if len(video) == 0 {
				segStart = tag.Timestamp
			}
			video = append(video, fmp4.Sample{CTS: tag.CompositionTime, Key: key, Data: append([]byte(nil), body...)})
			lastVideo = tag.Timestamp
		}
	}
}

// RFC 6381 codecs string, ISO/IEC 14496-15 Annex E.
func hevcCodec(r h265.HEVCDecoderConfigurationRecord) string {
	tier := "L"
	if r.GeneralTierFlag == 1 {
		tier = "H"
	}
	s := fmt.Sprintf("hvc1.%s%d.%x.%s%d", []string{"", "A", "B", "C"}[r.GeneralProfileSpace&3], r.GeneralProfileIDC,
		bits.Reverse32(r.GeneralProfileCompatibilityFlags), tier, r.GeneralLevelIDC)
	c := r.GeneralConstraintIndicatorFlags[:]
	for len(c) > 0 && c[len(c)-1] == 0 {
		c = c[:len(c)-1]
	}
	for _, b := range c {
		s += "." + strconv.FormatUint(uint64(b), 16)
	}
	return s
}
