package main

import (
	"math"
	"sort"
)

const WindowSize = 512

func ExtractPeaksWindow(in []*PCMSample) []*PCMSample {

	cur := WindowSize

	lhsArr, rhsArr := in[cur-WindowSize:cur], in[cur:cur+WindowSize]

	lhs, rhs := 0, 0

	for _, e := range lhsArr {
		lhs += int(math.Abs(float64(e.v)))
	}

	for _, e := range rhsArr {
		rhs += int(math.Abs(float64(e.v)))
	}

	res := []*PCMSample{}
	for cur+WindowSize <= len(in) {

		lhsArr, rhsArr = in[cur-WindowSize:cur], in[cur:cur+WindowSize]

		lhs, rhs := 0, 0

		for _, e := range lhsArr {
			lhs += int(math.Abs(float64(e.v)))
		}

		for _, e := range rhsArr {
			rhs += int(math.Abs(float64(e.v)))
		}

		if (rhs > 100000) && (float64(rhs) > (float64(3) * float64(lhs))) {
			res = append(res, &PCMSample{idx: cur, sec: float64(cur) / 48000, v: in[cur].v, lhs: lhs, rhs: rhs})
			cur += WindowSize
		} else {

			cur++

		}

	}

	sort.SliceStable(res, func(i, j int) bool { return res[i].sec < res[j].sec })

	return res

}
