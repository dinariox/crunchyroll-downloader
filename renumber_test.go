package main

import (
	"reflect"
	"testing"
)

func numbersAndIDs(eps []SeasonEpisode) ([]int, []string) {
	var nums []int
	var ids []string
	for _, ep := range eps {
		nums = append(nums, ep.EpisodeNumber)
		ids = append(ids, ep.ID)
	}
	return nums, ids
}

func TestRenumberSeason(t *testing.T) {
	tests := []struct {
		name     string
		in       []SeasonEpisode
		wantNums []int
		wantIDs  []string
	}{
		{
			name:     "continued numbering",
			in:       []SeasonEpisode{{ID: "a", EpisodeNumber: 49, SequenceNumber: 49}, {ID: "b", EpisodeNumber: 50, SequenceNumber: 50}, {ID: "c", EpisodeNumber: 51, SequenceNumber: 51}},
			wantNums: []int{1, 2, 3},
			wantIDs:  []string{"a", "b", "c"},
		},
		{
			// As Crunchyroll lists them: a recap labelled "24.9" with
			// episode_number 24 opens the season, and "36.5" keeps 36.
			name: "labelled specials keep their episode_number",
			in: []SeasonEpisode{
				{ID: "sp1", Episode: "24.9", EpisodeNumber: 24, SequenceNumber: 1},
				{ID: "a", Episode: "25", EpisodeNumber: 25, SequenceNumber: 2},
				{ID: "b", Episode: "36", EpisodeNumber: 36, SequenceNumber: 3},
				{ID: "sp2", Episode: "36.5", EpisodeNumber: 36, SequenceNumber: 4},
				{ID: "c", Episode: "37", EpisodeNumber: 37, SequenceNumber: 5},
				{ID: "ova", Episode: "OVA", EpisodeNumber: 38, SequenceNumber: 6},
			},
			wantNums: []int{0, 1, 2, 0, 3, 0},
			wantIDs:  []string{"sp1", "a", "b", "sp2", "c", "ova"},
		},
		{
			name:     "prologue labelled 0 without episode_number",
			in:       []SeasonEpisode{{ID: "p", Episode: "0", SequenceNumber: 1}, {ID: "a", Episode: "1", EpisodeNumber: 1, SequenceNumber: 2}},
			wantNums: []int{0, 1},
			wantIDs:  []string{"p", "a"},
		},
		{
			name:     "listed out of order",
			in:       []SeasonEpisode{{ID: "b", EpisodeNumber: 26, SequenceNumber: 2}, {ID: "sp", SequenceNumber: 1.5}, {ID: "a", EpisodeNumber: 25, SequenceNumber: 1}},
			wantNums: []int{1, 0, 2},
			wantIDs:  []string{"a", "sp", "b"},
		},
		{
			name:     "gap in Crunchyroll's numbers",
			in:       []SeasonEpisode{{ID: "a", EpisodeNumber: 13, SequenceNumber: 13}, {ID: "b", EpisodeNumber: 15, SequenceNumber: 15}},
			wantNums: []int{1, 2},
			wantIDs:  []string{"a", "b"},
		},
		{
			name:     "no sequence numbers: sort regulars, specials stay put",
			in:       []SeasonEpisode{{ID: "b", EpisodeNumber: 8}, {ID: "sp"}, {ID: "a", EpisodeNumber: 7}},
			wantNums: []int{1, 0, 2},
			wantIDs:  []string{"a", "sp", "b"},
		},
		{
			name:     "already starting at 1",
			in:       []SeasonEpisode{{ID: "a", EpisodeNumber: 1, SequenceNumber: 1}, {ID: "b", EpisodeNumber: 2, SequenceNumber: 2}},
			wantNums: []int{1, 2},
			wantIDs:  []string{"a", "b"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := append([]SeasonEpisode(nil), tt.in...)
			nums, ids := numbersAndIDs(renumberSeason(tt.in))
			if !reflect.DeepEqual(nums, tt.wantNums) || !reflect.DeepEqual(ids, tt.wantIDs) {
				t.Errorf("got numbers %v ids %v, want %v %v", nums, ids, tt.wantNums, tt.wantIDs)
			}
			if !reflect.DeepEqual(tt.in, before) {
				t.Errorf("input was modified")
			}
		})
	}
}

func TestMatchesEpisode(t *testing.T) {
	ep := SeasonEpisode{ID: "main", Versions: []*DubVersion{{GUID: "dub-de"}, nil}}
	for id, want := range map[string]bool{"main": true, "dub-de": true, "other": false} {
		if got := matchesEpisode(ep, id); got != want {
			t.Errorf("matchesEpisode(%q) = %v, want %v", id, got, want)
		}
	}
}
