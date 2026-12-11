package remux

import (
	"testing"

	"github.com/guowanghushifu/mkv-maker/internal/media/bdinfo"
)

func TestBuildFilenameIncludesHDRAndDefaultAudio(t *testing.T) {
	draft := Draft{
		Title: "Nightcrawler",
		Video: VideoTrack{
			Resolution: "2160p",
			Codec:      "HEVC",
			HDRType:    "DV.HDR",
		},
		Audio: []AudioTrack{
			{Name: "English", CodecLabel: "TrueHD.7.1.Atmos", Default: true, Selected: true},
		},
	}

	got := BuildFilename(draft)
	want := "Nightcrawler.BluRay.Remux.DV.HDR.2160p.HEVC.TrueHD.7.1.Atmos.mkv"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestBuildFilenameUsesSelectedAudioWhenNoSelectedDefault(t *testing.T) {
	draft := Draft{
		Title: "Nightcrawler",
		Video: VideoTrack{
			Resolution: "2160p",
			Codec:      "HEVC",
			HDRType:    "DV.HDR",
		},
		Audio: []AudioTrack{
			{Name: "English", CodecLabel: "DTS-HD.MA.5.1", Selected: true},
		},
	}

	got := BuildFilename(draft)
	want := "Nightcrawler.BluRay.Remux.DV.HDR.2160p.HEVC.DTS-HD.MA.5.1.mkv"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestBuildFilenameUsesExistingAudioCodecLabelsWithoutRenormalizing(t *testing.T) {
	tests := []struct {
		name       string
		codecLabel string
		want       string
	}{
		{
			name:       "keeps dts hd ma codec label as provided",
			codecLabel: "DTS_HD.MA.5.1",
			want:       "Nightcrawler.BluRay.Remux.HDR.2160p.HEVC.DTS.HD.MA.5.1.mkv",
		},
		{
			name:       "preserves side annotation exactly as provided",
			codecLabel: "DD.5.1(side)",
			want:       "Nightcrawler.BluRay.Remux.HDR.2160p.HEVC.DD.5.1(side).mkv",
		},
		{
			name:       "falls back to unknown audio when codec label is empty",
			codecLabel: "",
			want:       "Nightcrawler.BluRay.Remux.HDR.2160p.HEVC.UnknownAudio.mkv",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			draft := Draft{
				Title: "Nightcrawler",
				Video: VideoTrack{
					Resolution: "2160p",
					Codec:      "HEVC",
					HDRType:    "HDR",
				},
				Audio: []AudioTrack{{CodecLabel: tt.codecLabel, Selected: true, Default: true}},
			}

			got := BuildFilename(draft)
			if got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestBuildFilenameAddsDVWhenEnabled(t *testing.T) {
	draft := Draft{
		Title:    "Nightcrawler",
		EnableDV: true,
		Video: VideoTrack{
			Resolution: "2160p",
			Codec:      "HEVC",
		},
	}

	got := BuildFilename(draft)
	want := "Nightcrawler.BluRay.Remux.DV.2160p.HEVC.UnknownAudio.mkv"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestBuildFilenameSanitizesIllegalCharacters(t *testing.T) {
	draft := Draft{
		Title: "Foo/Bar: The Cut",
		Video: VideoTrack{
			Resolution: "2160p",
			Codec:      "HEVC",
			HDRType:    "HDR",
		},
		Audio: []AudioTrack{
			{CodecLabel: "DTS-HD.MA.5.1", Selected: true, Default: true},
		},
	}

	got := BuildFilename(draft)
	want := "FooBar.The.Cut.BluRay.Remux.HDR.2160p.HEVC.DTS-HD.MA.5.1.mkv"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestBuildFilenamePreservesASCIIParenthesesAndRewritesUnderscores(t *testing.T) {
	draft := Draft{
		Title: "Alien_(1979)",
		Video: VideoTrack{
			Resolution: "2160p",
			Codec:      "HEVC",
			HDRType:    "HDR",
		},
		Audio: []AudioTrack{
			{CodecLabel: "DTS_HD.MA.5.1", Selected: true, Default: true},
		},
	}

	got := BuildFilename(draft)
	want := "Alien.(1979).BluRay.Remux.HDR.2160p.HEVC.DTS.HD.MA.5.1.mkv"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestBuildFilenameStripsAtSignReleaseGroupAndKeepsHDR10(t *testing.T) {
	draft := Draft{
		Title: "Suzume no Tojimari 2022 V2 ULTRAHD BluRay 2160p HEVC DTS-HD MA 5.1-sGnB@CHDBits",
		Video: VideoTrack{Resolution: "2160p", Codec: "HEVC", HDRType: "HDR10"},
		Audio: []AudioTrack{{CodecLabel: "DTS-HD.MA.5.1", Default: true, Selected: true}},
	}

	got := BuildFilename(draft)
	want := "Suzume.no.Tojimari.2022.UHD.BluRay.Remux.HDR10.2160p.HEVC.DTS-HD.MA.5.1.mkv"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestBuildFilenameDoesNotRepeatMetadataAndStripsReleaseGroup(t *testing.T) {
	draft := Draft{
		Title: "The.Flowers.of.War.2011.BluRay.1080p.AVC.TrueHD7.1-TTG",
		Video: VideoTrack{Resolution: "1080p", Codec: "AVC"},
		Audio: []AudioTrack{{CodecLabel: "TrueHD.7.1", Default: true, Selected: true}},
	}

	got := BuildFilename(draft)
	want := "The.Flowers.of.War.2011.BluRay.Remux.1080p.AVC.TrueHD.7.1.mkv"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestBuildFilenameDetectsDolbyVisionSpellings(t *testing.T) {
	tests := []struct {
		hdrType string
		want    string
	}{
		{"DV", "Nightcrawler.BluRay.Remux.DV.2160p.HEVC.UnknownAudio.mkv"},
		{"Dovi", "Nightcrawler.BluRay.Remux.DV.2160p.HEVC.UnknownAudio.mkv"},
		{"DoVi", "Nightcrawler.BluRay.Remux.DV.2160p.HEVC.UnknownAudio.mkv"},
		{"Dolby Vision", "Nightcrawler.BluRay.Remux.DV.2160p.HEVC.UnknownAudio.mkv"},
		{"HDR10", "Nightcrawler.BluRay.Remux.HDR10.2160p.HEVC.UnknownAudio.mkv"},
	}

	for _, tt := range tests {
		t.Run(tt.hdrType, func(t *testing.T) {
			draft := Draft{
				Title: "Nightcrawler",
				Video: VideoTrack{Resolution: "2160p", Codec: "HEVC", HDRType: tt.hdrType},
			}

			got := BuildFilename(draft)
			if got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestFilenameFromBDInfoVideoRows(t *testing.T) {
	const title = "Rise.of.the.Planet.of.the.Apes.2011.ULTRAHD.BluRay.2160p.HEVC.DTS-HD.MA.5.1-sGnB@CHDBits"
	for _, tc := range []struct {
		main, enhancement, want string
	}{
		{"HDR", "", "HDR."},
		{"HDR10", "Dolby Vision Enhancement Layer", "DV.HDR10."},
		{"HDR10+", "Dolby Vision FEL", "DV.HDR10+."},
		{"HDR10+", "", "HDR10+."},
		{"HLG", "", "HLG."},
		{"SDR", "", "SDR."},
		{"Dolby Vision", "", "DV."},
		{"", "", ""},
	} {
		raw := "PLAYLIST: 00800.MPLS\nVIDEO:\nMPEG-H HEVC Video  45000 kbps  2160p / Main 10 / " + tc.main + " / BT.2020"
		if tc.enhancement != "" {
			raw += "\n* MPEG-H HEVC Video  2000 kbps  1080p / " + tc.enhancement
		}
		raw += "\nSUBTITLES:\nChinese  15 kbps  HDR10 and Dolby Vision commentary"
		parsed, err := bdinfo.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}
		got := BuildFilename(Draft{Title: title, EnableDV: parsed.DVMergeEnabled,
			Video: VideoTrack{Resolution: parsed.Video.Resolution, Codec: parsed.Video.Codec, HDRType: parsed.Video.HDRType},
			Audio: []AudioTrack{{CodecLabel: "DTS-HD.MA.5.1", Selected: true}}})
		want := "Rise.of.the.Planet.of.the.Apes.2011.UHD.BluRay.Remux." + tc.want + "2160p.HEVC.DTS-HD.MA.5.1.mkv"
		if got != want {
			t.Errorf("main %q enhancement %q: got %q, want %q", tc.main, tc.enhancement, got, want)
		}
	}
}
