package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"sort"
	"strings"

	"github.com/go-audio/wav"

	"gonum.org/v1/gonum/dsp/fourier"

	"gitlab.com/gomidi/midi/v2"
	"gitlab.com/gomidi/midi/v2/smf"
)

type PCMSample struct {
	v   int
	idx int
	sec float64

	lhs, rhs int

	freq float64
}

type FFTResult struct {
	Sec, Freq, Mag float64
}

type Note struct {
	Sec    float64
	Desc   string
	Octave int
	Freq   float64
}

const (
	PPQN          = 480 // pulses per quarter note
	BPM           = 120
	NOTE_DURATION = 0.5 // seconds
)

func secondsToTicks(seconds float64) uint64 {
	// Calculate ticks from seconds
	// MIDI tick = (seconds * PPQN * BPM) / 60
	return uint64(seconds * float64(PPQN) * float64(BPM) / 60.0)
}

func ExtractPeaks(in []*PCMSample, interval float64) []*PCMSample {

	res := []*PCMSample{}
	sort.SliceStable(in, func(i, j int) bool { return in[i].v > in[j].v })

	for i := 0; i < len(in); i++ {

		e := in[i]
		found := false

		for _, f := range res {
			if math.Abs(float64(f.sec-e.sec)) <= interval {
				found = true
				break
			}
		}

		if !found {
			res = append(res, e)
		}

	}

	sort.SliceStable(res, func(i, j int) bool { return res[i].sec < res[j].sec })

	return res

}

func ExtractPeaksSilence(in []*PCMSample) []*PCMSample {

	cur := []*PCMSample{}
	peaks := []*PCMSample{}

	i := 0
	for (i + 2) < len(in) {

		if math.Abs(float64(in[i].v)) > 10 {
			if len(cur) > 16000 {
				peaks = append(peaks, in[i])
			}
			cur = []*PCMSample{}

		} else {
			cur = append(cur, &PCMSample{v: in[i].v, idx: i, sec: float64(i) / float64(48000)})
		}
		i++

	}

	return peaks

}

func ExtractFrequencies(in []*PCMSample, peaks []*PCMSample) []*FFTResult {

	result := []*FFTResult{}

	for j := 0; j < len(peaks)-1; j++ {

		t := []float64{}

		start := peaks[j].idx
		end := peaks[j+1].idx

		for i := start; i < end; i++ {
			t = append(t, float64(in[i].v))

		}

		newLength := 1 << int(math.Ceil(math.Log2(float64(len(t)))))
		diff := newLength - len(t)

		t = append(t, make([]float64, diff)...)

		fft := fourier.NewFFT(len(t))
		spectrum := fft.Coefficients(nil, t)

		res := []*FFTResult{}

		for i, c := range spectrum {
			frequency := float64(i) * float64(48000) / float64(len(t))
			magnitude := cmplxAbs(c)

			res = append(res, &FFTResult{Freq: frequency, Mag: magnitude, Sec: peaks[j].sec})
		}

		sort.SliceStable(res, func(i, j int) bool { return res[i].Mag > res[j].Mag })

		result = append(result, res[0])

	}

	keep := []*FFTResult{}

	for _, e := range result {
		if (len(keep) == 0) || (e.Freq != keep[len(keep)-1].Freq) {
			keep = append(keep, e)
		}
	}

	return keep

}

func ExtractFrequenciesNew(in []*PCMSample, peaks []*PCMSample) []*FFTResult {

	res := []*FFTResult{}

	for j := 0; j < len(peaks)-1; j++ {

		t := []int{}

		start := peaks[j].idx
		end := peaks[j+1].idx

		for i := start; i < end; i += 2 {
			t = append(t, in[i].v)
		}

		zeroCount := 0
		for i := 0; i < len(t)-1; i++ {

			if (t[i] != 0) && (t[i+1] == 0) {
				zeroCount++
			}

		}

		if zeroCount > 10 {
			log.Printf("%v zeros", zeroCount)

		}

	}

	return res

}

func ExtractNotes(in []*FFTResult) []*Note {
	notes := []*Note{
		&Note{Desc: "C", Octave: 0, Freq: 16.35},
		&Note{Desc: "C#", Octave: 0, Freq: 17.32},
		&Note{Desc: "D", Octave: 0, Freq: 18.35},
		&Note{Desc: "D#", Octave: 0, Freq: 19.45},
		&Note{Desc: "E", Octave: 0, Freq: 20.6},
		&Note{Desc: "F", Octave: 0, Freq: 21.83},
		&Note{Desc: "F#", Octave: 0, Freq: 23.12},
		&Note{Desc: "G", Octave: 0, Freq: 24.5},
		&Note{Desc: "G#", Octave: 0, Freq: 25.96},
		&Note{Desc: "A", Octave: 0, Freq: 27.5},
		&Note{Desc: "A#", Octave: 0, Freq: 29.14},
		&Note{Desc: "B", Octave: 0, Freq: 30.87},
	}
	res := []*Note{}

	for _, note := range in {

		found := false
		octave := 0

		f := note.Freq

		for !found {

			if f > 32.7 {
				f /= 2.0
				octave++
			} else {
				found = true

				distance := 1000.0
				output := &Note{}

				for _, e := range notes {
					d := math.Abs(e.Freq - f)
					if d < distance {
						output = &Note{Sec: float64(note.Sec), Desc: e.Desc, Octave: octave, Freq: note.Freq}
						distance = d
					}
				}

				res = append(res, output)
			}

		}
	}

	return res

}

// Calculate complex magnitude
func cmplxAbs(c complex128) float64 {
	return math.Hypot(real(c), imag(c))
}

func noteToMIDINumber(note string, octave int) (uint8, error) {
	note = strings.ToUpper(note)
	noteMap := map[string]int{
		"C": 0, "C#": 1, "D": 2, "D#": 3, "E": 4,
		"F": 5, "F#": 6, "G": 7, "G#": 8, "A": 9, "A#": 10, "B": 11,
	}
	val, ok := noteMap[note]
	if !ok {
		return 0, fmt.Errorf("invalid note: %s", note)
	}
	return uint8((octave+1)*12 + val), nil
}

func noteToKey(n string, o int) uint8 {
	nm := map[string]int{"C": 0, "C#": 1, "D": 2, "D#": 3, "E": 4, "F": 5, "F#": 6, "G": 7, "G#": 8, "A": 9, "A#": 10, "B": 11}
	return uint8((o+1)*12 + nm[strings.ToUpper(n)])
}

func SaveToMidi(filename string, notes []*Note) {

	const ticksPerQ = 480 // resolution: ticks per quarter
	smfFile := smf.New()
	smfFile.TimeFormat = smf.MetricTicks(ticksPerQ)

	tr := &smf.Track{}
	lastMs := 0

	for _, e := range notes {
		delta := uint32((int(1000*e.Sec) - lastMs) * ticksPerQ / 1000)
		lastMs = int(1000 * e.Sec)

		key := noteToKey(e.Desc, e.Octave)
		tr.Add(delta, midi.NoteOn(0, key, 100))
		durationTicks := uint32(333 * ticksPerQ / 1000) // fixed 300 ms
		tr.Add(durationTicks, midi.NoteOff(0, key))
	}

	tr.Close(0) // automatically adds End‑Of‑Track meta-event :contentReference[oaicite:2]{index=2}
	smfFile.Add(*tr)

	out, err := os.Create("output.mid")
	if err != nil {
		panic(err)
	}
	defer out.Close()
	if _, err := smfFile.WriteTo(out); err != nil {
		panic(err)
	}

}

func main() {

	//MagicPowder_250705.wav

	f, err := os.Open("bandicam 2025-07-23 15-39-03-549.wav")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	d := wav.NewDecoder(f)

	a, err := d.FullPCMBuffer()
	_ = a

	pcmbuffer := []*PCMSample{}

	for idx := 0; idx < len(a.Data); idx += 2 {
		v := a.Data[idx]
		pcmbuffer = append(pcmbuffer, &PCMSample{v: v, idx: len(pcmbuffer), sec: float64(len(pcmbuffer)) / float64(a.Format.SampleRate)})

	}

	//peaks := ExtractPeaks(pcmbuffer, 0.35)

	//	peaks := ExtractPeaksSilence(pcmbuffer)
	//	peaks := ExtractPeaksWindow(pcmbuffer)

	peaks := ExtractIntegrals(pcmbuffer)

	//ExtractFrequenciesNew(pcmbuffer, peaks)

	//frequencies := ExtractFrequencies(pcmbuffer, peaks)

	n := ExtractNotes(peaks)

	SaveToMidi("output.mid", n)
	fmt.Println("MIDI file written to output.mid")

	log.Print("Done")

}
