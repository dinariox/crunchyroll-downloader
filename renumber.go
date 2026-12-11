package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// isSpecial reports whether an episode sits outside the regular numbering:
// recaps and half episodes ("24.5"), OVAs ("OVA") and prologues ("0").
// Crunchyroll often still sets their episode_number (24.5 has 24), so the
// label decides; only without a label does a missing number count.
func isSpecial(ep SeasonEpisode) bool {
	label := strings.TrimSpace(ep.Episode)
	if label == "" {
		return ep.EpisodeNumber <= 0
	}
	n, err := strconv.Atoi(label)
	return err != nil || n <= 0
}

// renumberSeason numbers a season's regular episodes 1, 2, 3, ... in their
// order on Crunchyroll, for series whose episode numbers carry on across
// seasons (e.g. season 3 starting at episode 49). Specials keep 0 so they
// don't shift the numbering. The episodes are returned in that order.
//
// The order is Crunchyroll's sequence_number, the position within the season
// that also places specials between the regular episodes. If any episode
// lacks one, the original episode numbers are used instead, with specials
// kept where the API listed them.
func renumberSeason(episodes []SeasonEpisode) []SeasonEpisode {
	out := append([]SeasonEpisode(nil), episodes...)

	bySequence := true
	for _, ep := range out {
		if ep.SequenceNumber <= 0 {
			bySequence = false
			break
		}
	}
	if bySequence {
		sort.SliceStable(out, func(i, j int) bool {
			return out[i].SequenceNumber < out[j].SequenceNumber
		})
	} else {
		// Sort only the regular episodes among themselves; specials stay put.
		var regular []SeasonEpisode
		for _, ep := range out {
			if !isSpecial(ep) {
				regular = append(regular, ep)
			}
		}
		sort.SliceStable(regular, func(i, j int) bool {
			return regular[i].EpisodeNumber < regular[j].EpisodeNumber
		})
		r := 0
		for i := range out {
			if !isSpecial(out[i]) {
				out[i] = regular[r]
				r++
			}
		}
	}

	next := 1
	for i := range out {
		if isSpecial(out[i]) {
			out[i].EpisodeNumber = 0
			continue
		}
		out[i].EpisodeNumber = next
		next++
	}
	return out
}

// matchesEpisode reports whether id is ep's own ID or the ID of one of its
// dubs, since an episode link may point at any dub of the episode.
func matchesEpisode(ep SeasonEpisode, id string) bool {
	if ep.ID == id {
		return true
	}
	for _, v := range ep.Versions {
		if v != nil && v.GUID == id {
			return true
		}
	}
	return false
}

// applySeasonNumbering gives a single episode (from an episode link) its
// position within its season, by loading the season's episode list. If that
// fails, the episode keeps Crunchyroll's number.
func applySeasonNumbering(id string, info *EpisodeInfo) {
	seasonID := info.EpisodeMetadata.SeasonID
	if seasonID == "" {
		fmt.Println("! Couldn't find this episode's season; keeping Crunchyroll's episode number.")
		return
	}
	// getSeasonEpisodes already renumbers when -season-episode-numbers is set.
	for _, ep := range getSeasonEpisodes(seasonID, "", "") {
		if matchesEpisode(ep, id) {
			info.EpisodeMetadata.EpisodeNumber = ep.EpisodeNumber
			return
		}
	}
	fmt.Println("! Couldn't find this episode in its season's list; keeping Crunchyroll's episode number.")
}
