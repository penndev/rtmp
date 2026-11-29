package adapter

import (
	"fmt"
	"html"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

type dashSegment struct {
	number   int
	start    uint32 // ms
	duration uint32 // ms
}

type dashLive struct {
	availabilityStart time.Time
	videoCodec        string
	audioCodec        string
	audioRate         uint32
	segments          []dashSegment
	endList           bool
}

var (
	dashPlayMu sync.Mutex
	dashPlay   = map[string]*dashLive{}
)

func WriteMpd(w http.ResponseWriter, r *http.Request, name string) {
	dashPlayMu.Lock()
	var live dashLive
	if p := dashPlay[name]; p != nil {
		live = *p
		live.segments = slices.Clone(p.segments)
	}
	dashPlayMu.Unlock()
	if len(live.segments) == 0 {
		http.NotFound(w, r)
		return
	}

	first := live.segments[0]
	var total uint32
	var timeline strings.Builder
	for _, s := range live.segments {
		fmt.Fprintf(&timeline, "<S t=\"%d\" d=\"%d\"/>", s.start, s.duration)
		total += s.duration
	}
	// static: the window starts at the first listed segment instead of media time 0
	offset := ""
	if live.endList {
		offset = fmt.Sprintf(` presentationTimeOffset="%d"`, first.start)
	}
	dir := html.EscapeString(name)
	template := fmt.Sprintf(`<SegmentTemplate timescale="1000"%s startNumber="%d" initialization="runtime/%s/$RepresentationID$_init.mp4" media="runtime/%s/$RepresentationID$_$Number$.m4s"><SegmentTimeline>%s</SegmentTimeline></SegmentTemplate>`,
		offset, first.number, dir, dir, timeline.String())

	var b strings.Builder
	b.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	b.WriteString(`<MPD xmlns="urn:mpeg:dash:schema:mpd:2011" profiles="urn:mpeg:dash:profile:isoff-live:2011" minBufferTime="PT2S"`)
	if live.endList {
		fmt.Fprintf(&b, ` type="static" mediaPresentationDuration="PT%.3fS"`, float64(total)/1000)
	} else {
		fmt.Fprintf(&b, ` type="dynamic" availabilityStartTime="%s" publishTime="%s" minimumUpdatePeriod="PT%dS" timeShiftBufferDepth="PT%.3fS" suggestedPresentationDelay="PT%dS"`,
			live.availabilityStart.UTC().Format(time.RFC3339Nano), time.Now().UTC().Format(time.RFC3339Nano),
			liveItemDuration/1000, float64(total)/1000, 2*liveItemDuration/1000)
	}
	b.WriteString(">\n<Period id=\"0\" start=\"PT0S\">\n")
	fmt.Fprintf(&b, "<AdaptationSet contentType=\"video\" mimeType=\"video/mp4\" segmentAlignment=\"true\" startWithSAP=\"1\">%s<Representation id=\"video\" codecs=\"%s\" bandwidth=\"2000000\"/></AdaptationSet>\n",
		template, live.videoCodec)
	if live.audioCodec != "" {
		fmt.Fprintf(&b, "<AdaptationSet contentType=\"audio\" mimeType=\"audio/mp4\" segmentAlignment=\"true\" startWithSAP=\"1\">%s<Representation id=\"audio\" codecs=\"%s\" audioSamplingRate=\"%d\" bandwidth=\"128000\"/></AdaptationSet>\n",
			template, live.audioCodec, live.audioRate)
	}
	b.WriteString("</Period>\n</MPD>\n")

	w.Header().Set("Content-Type", "application/dash+xml")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	_, _ = w.Write([]byte(b.String()))
}
