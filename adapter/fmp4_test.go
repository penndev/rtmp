package adapter

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/penndev/rtmp/codec/flv"
)

func TestAdapterFmp4FFmpeg(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	for _, codec := range []string{"libx264", "libx265"} {
		t.Run(codec, func(t *testing.T) {
			name := "adapter-fmp4-" + codec
			in := t.TempDir() + "/in.flv"
			cmd := exec.Command("ffmpeg", "-hide_banner", "-loglevel", "error",
				"-f", "lavfi", "-i", "testsrc=size=160x120:rate=10",
				"-f", "lavfi", "-i", "sine=frequency=440:sample_rate=44100",
				"-t", "5", "-c:v", codec, "-g", "10", "-pix_fmt", "yuv420p", "-c:a", "aac",
				"-f", "flv", in)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Skipf("ffmpeg: %v %s", err, out)
			}
			f, err := os.Open(in)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			sub := &chanSub{ch: make(chan any, 1024)}
			err = flv.Reader(f, func(*flv.FLV) func(*flv.Tag) error {
				return func(tag *flv.Tag) error {
					sub.ch <- tagMsg{tag.TagType, tag.Timestamp, append([]byte(nil), tag.Data...)}
					return nil
				}
			})
			if err != nil {
				t.Fatal(err)
			}
			close(sub.ch)
			defer func() {
				dashPlayMu.Lock()
				delete(dashPlay, name)
				dashPlayMu.Unlock()
				os.RemoveAll(filepath.Join("runtime", name))
			}()
			AdapterFmp4(name, sub)

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.HasSuffix(r.URL.Path, ".mpd") {
					WriteMpd(w, r, strings.TrimSuffix(filepath.Base(r.URL.Path), ".mpd"))
					return
				}
				http.StripPrefix("/runtime/", http.FileServer(http.Dir("runtime"))).ServeHTTP(w, r)
			}))
			defer srv.Close()
			probe := exec.Command("ffprobe", "-hide_banner", "-loglevel", "error",
				"-show_entries", "stream=codec_name,width,height", "-of", "csv=p=0", srv.URL+"/"+name+".mpd")
			out, err := probe.CombinedOutput()
			if err != nil {
				t.Fatalf("ffprobe: %v %s", err, out)
			}
			want := map[string]string{"libx264": "h264,160,120", "libx265": "hevc,160,120"}[codec]
			if got := string(out); !strings.Contains(got, want) || !strings.Contains(got, "aac") {
				t.Fatalf("streams:\n%s", got)
			}
			dec := exec.Command("ffmpeg", "-hide_banner", "-loglevel", "error", "-xerror",
				"-i", srv.URL+"/"+name+".mpd", "-map", "0", "-f", "null", "-")
			if out, err := dec.CombinedOutput(); err != nil {
				t.Fatalf("decode: %v %s", err, out)
			}
		})
	}
}
