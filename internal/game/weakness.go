package game

import (
	"sort"
	"unicode"
)

type KeyStat struct {
	Hits    int   `json:"hits"`
	Misses  int   `json:"misses"`
	TotalMS int64 `json:"total_ms"`
}

func (k KeyStat) ErrorRate() float64 {
	if k.Hits == 0 {
		return 0
	}
	return float64(k.Misses) / float64(k.Hits)
}

func (k KeyStat) AvgMS() float64 {
	if k.Hits == 0 {
		return 0
	}
	return float64(k.TotalMS) / float64(k.Hits)
}

type KeyWeakness struct {
	Key       string
	Hits      int
	Misses    int
	ErrorRate float64
	AvgMS     float64
	Score     float64
}

func CanonicalKey(r rune) (string, bool) {
	if r >= 'A' && r <= 'Z' {
		return string(unicode.ToLower(r)), true
	}
	if r >= 33 && r <= 126 {
		return string(r), true
	}
	return "", false
}

func MergeKeyStats(dst, src map[string]KeyStat) map[string]KeyStat {
	if dst == nil {
		dst = make(map[string]KeyStat, len(src))
	}
	for k, v := range src {
		cur := dst[k]
		cur.Hits += v.Hits
		cur.Misses += v.Misses
		cur.TotalMS += v.TotalMS
		dst[k] = cur
	}
	return dst
}

func RankWeakKeys(stats map[string]KeyStat, limit int) []KeyWeakness {
	if len(stats) == 0 || limit <= 0 {
		return nil
	}

	minHits := 3
	if !hasMinHits(stats, minHits) {
		minHits = 1
	}

	median := medianLatency(stats, minHits)
	var ranked []KeyWeakness
	for k, s := range stats {
		if s.Hits < minHits {
			continue
		}
		errRate := s.ErrorRate()
		avgMS := s.AvgMS()

		confidence := float64(s.Hits) / float64(s.Hits+4)
		errScore := errRate * 100.0 * confidence

		slowScore := 0.0
		if median > 0 && avgMS > median {
			slowScore = ((avgMS - median) / median) * 20.0 * confidence
			if slowScore > 30.0 {
				slowScore = 30.0
			}
		}

		score := errScore + slowScore
		ranked = append(ranked, KeyWeakness{
			Key:       k,
			Hits:      s.Hits,
			Misses:    s.Misses,
			ErrorRate: errRate,
			AvgMS:     avgMS,
			Score:     score,
		})
	}

	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].Score != ranked[j].Score {
			return ranked[i].Score > ranked[j].Score
		}
		if ranked[i].Misses != ranked[j].Misses {
			return ranked[i].Misses > ranked[j].Misses
		}
		return ranked[i].Key < ranked[j].Key
	})

	if len(ranked) > limit {
		ranked = ranked[:limit]
	}
	return ranked
}

func WeakKeyNames(stats map[string]KeyStat, limit int) []string {
	ranked := RankWeakKeys(stats, limit)
	if len(ranked) == 0 {
		return nil
	}
	out := make([]string, len(ranked))
	for i, w := range ranked {
		out[i] = w.Key
	}
	return out
}

func hasMinHits(stats map[string]KeyStat, minHits int) bool {
	for _, s := range stats {
		if s.Hits >= minHits {
			return true
		}
	}
	return false
}

func medianLatency(stats map[string]KeyStat, minHits int) float64 {
	var vals []float64
	for _, s := range stats {
		if s.Hits >= minHits && s.TotalMS > 0 {
			vals = append(vals, s.AvgMS())
		}
	}
	if len(vals) == 0 {
		return 0
	}
	sort.Float64s(vals)
	mid := len(vals) / 2
	if len(vals)%2 == 0 {
		return (vals[mid-1] + vals[mid]) / 2.0
	}
	return vals[mid]
}
