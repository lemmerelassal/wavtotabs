package main

import (
	"math"
	"sort"
)

type Integral struct {
	start, end int
	sec        float64

	sum int
}

const BeatsPerMinute = 180

func ExtractIntegrals(in []*PCMSample) []*PCMSample {

	temp := []*Integral{}
	cur := 0
	for cur < len(in) {

		start := cur
		sum := 0

		for (cur < len(in)) && (in[cur].v == 0) {
			cur++
		}
		for (cur < len(in)) && (in[cur].v > 0) {

			sum += in[cur].v
			cur++
		}
		for (cur < len(in)) && (in[cur].v == 0) {
			cur++
		}
		for (cur < len(in)) && (in[cur].v < 0) {
			sum -= in[cur].v

			cur++

		}

		temp = append(temp, &Integral{start: start, end: cur, sum: sum, sec: float64(start) / 48000})

		cur++

		_ = start
	}

	filtered := []*Integral{}

	for i := 1; i < (len(temp) - 1); i++ {
		if (temp[i].sum > temp[i-1].sum) && (temp[i].sum > temp[i+1].sum) {
			filtered = append(filtered, temp[i])
		}
	}

	sort.SliceStable(filtered, func(i, j int) bool { return filtered[i].sum > filtered[j].sum })

	bps := float64(BeatsPerMinute) / 60

	secDiff := 1.0 / bps

	res := []*PCMSample{}
	for _, e := range filtered {

		found := false

		for _, f := range res {
			if math.Abs(e.sec-f.sec) < secDiff {
				found = true
			}
		}

		if !found {
			res = append(res, &PCMSample{v: e.sum, idx: e.start, sec: e.sec})
		}

	}

	sort.SliceStable(res, func(i, j int) bool { return res[i].sec < res[j].sec })

	return res

}
