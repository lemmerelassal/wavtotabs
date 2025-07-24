package main

func ExtractIntegrals(in []*PCMSample) {

	cur := 0
	for cur < len(in) {

		start := cur

		for (cur < len(in)) && (in[cur].v == 0) {
			cur++
		}
		for (cur < len(in)) && (in[cur].v > 0) {
			cur++
		}
		for (cur < len(in)) && (in[cur].v == 0) {
			cur++
		}
		for (cur < len(in)) && (in[cur].v < 0) {
			cur++
		}

		cur++

	}

}
