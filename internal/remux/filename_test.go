package remux

import "testing"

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
	want := "Nightcrawler - 2160p.BluRay.Remux.DV.HDR.HEVC.TrueHD.7.1.Atmos.mkv"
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
	want := "Nightcrawler - 2160p.BluRay.Remux.DV.HDR.HEVC.DTS-HD.MA.5.1.mkv"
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
			name:       "preserves dts hd ma alias separators exactly as provided",
			codecLabel: "DTS_HD.MA.5.1",
			want:       "Nightcrawler - 2160p.BluRay.Remux.HDR.HEVC.DTS.HD.MA.5.1.mkv",
		},
		{
			name:       "preserves side annotation exactly as provided",
			codecLabel: "DD.5.1(side)",
			want:       "Nightcrawler - 2160p.BluRay.Remux.HDR.HEVC.DD.5.1(side).mkv",
		},
		{
			name:       "falls back to unknown audio when codec label is empty",
			codecLabel: "",
			want:       "Nightcrawler - 2160p.BluRay.Remux.HDR.HEVC.UnknownAudio.mkv",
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
	want := "Nightcrawler - 2160p.BluRay.Remux.DV.HDR.HEVC.UnknownAudio.mkv"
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
	want := "FooBar The Cut - 2160p.BluRay.Remux.HDR.HEVC.DTS-HD.MA.5.1.mkv"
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
	want := "Alien.(1979) - 2160p.BluRay.Remux.HDR.HEVC.DTS.HD.MA.5.1.mkv"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestBuildFilenameStripsAtSignReleaseGroupAndKeepsHDR10(t *testing.T) {
	draft := Draft{
		Title: "Suzume no Tojimari 2022 V2 ULTRAHD BluRay 2160p HEVC DTS-HD MA 5.1-sGnb@CHDBits",
		Video: VideoTrack{Resolution: "2160p", Codec: "HEVC", HDRType: "HDR10"},
		Audio: []AudioTrack{{CodecLabel: "DTS-HD.MA.5.1", Default: true, Selected: true}},
	}

	got := BuildFilename(draft)
	want := "Suzume no Tojimari 2022 V2 ULTRAHD BluRay.Remux 2160p HEVC DTS-HD MA 5.1 - HDR10.mkv"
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
	want := "The.Flowers.of.War.2011.BluRay.Remux.1080p.AVC.TrueHD7.1.mkv"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}
