package main

import (
	"reflect"
	"testing"
)

func TestPreferredRequestLocale(t *testing.T) {
	tests := []struct {
		langs    []string
		fallback string
		want     string
	}{
		{[]string{"fr-FR", "ALL"}, "en-US", "fr-FR"},
		{[]string{"ALL", "fr-FR"}, "en-US", "fr-FR"},
		{[]string{"all"}, "ja-JP", "ja-JP"},
		{nil, "en-US", "en-US"},
	}
	for _, tc := range tests {
		if got := preferredRequestLocale(tc.langs, tc.fallback); got != tc.want {
			t.Errorf("preferredRequestLocale(%v, %q) = %q, want %q", tc.langs, tc.fallback, got, tc.want)
		}
	}
}

func TestParseUrl(t *testing.T) {
	tests := []struct {
		name            string
		url             string
		wantContentType string
		wantContentId   string
	}{
		{
			name:            "series without locale",
			url:             "https://www.crunchyroll.com/series/G0XHWM0D3/some-slug",
			wantContentType: "series",
			wantContentId:   "G0XHWM0D3",
		},
		{
			name:            "series with locale prefix",
			url:             "https://www.crunchyroll.com/fr/series/G0XHWM0D3/trapped-in-a-dating-sim-the-world-of-otome-games-is-tough-for-mobs",
			wantContentType: "series",
			wantContentId:   "G0XHWM0D3",
		},
		{
			name:            "watch with locale prefix",
			url:             "https://www.crunchyroll.com/fr/watch/G0XHWM0D3/episode-slug",
			wantContentType: "watch",
			wantContentId:   "G0XHWM0D3",
		},
		{
			name:            "trailing slash",
			url:             "https://www.crunchyroll.com/series/G0XHWM0D3/",
			wantContentType: "series",
			wantContentId:   "G0XHWM0D3",
		},
		{
			name:            "no content type",
			url:             "https://www.crunchyroll.com/",
			wantContentType: "",
			wantContentId:   "",
		},
		{
			name:            "content type at end without id",
			url:             "https://www.crunchyroll.com/series",
			wantContentType: "",
			wantContentId:   "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			contentType, contentId := parseUrl(tc.url)
			if contentType != tc.wantContentType || contentId != tc.wantContentId {
				t.Errorf("parseUrl(%q) = (%q, %q), want (%q, %q)",
					tc.url, contentType, contentId, tc.wantContentType, tc.wantContentId)
			}
		})
	}
}

func TestEpisodesFrom(t *testing.T) {
	eps := []SeasonEpisode{{EpisodeNumber: 0}, {EpisodeNumber: 1}, {EpisodeNumber: 2}, {EpisodeNumber: 3}}
	numbers := func(list []SeasonEpisode) []int {
		var out []int
		for _, ep := range list {
			out = append(out, ep.EpisodeNumber)
		}
		return out
	}
	tests := []struct {
		start int
		want  []int
	}{
		{0, []int{0, 1, 2, 3}},
		{1, []int{1, 2, 3}},
		{3, []int{3}},
		{4, nil},
	}
	for _, tt := range tests {
		got := numbers(episodesFrom(eps, tt.start))
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("episodesFrom(start=%d) = %v, want %v", tt.start, got, tt.want)
		}
	}
}
