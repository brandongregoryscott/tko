package engine

import "testing"

func TestPresetFor(t *testing.T) {
	want := map[Genre]GenrePreset{
		GenreHipHop:    {BPM: 90, NumSteps: 16},
		GenreBoomBap:   {BPM: 85, NumSteps: 16},
		GenreBreakcore: {BPM: 160, NumSteps: 32},
		GenreDowntempo: {BPM: 78, NumSteps: 32},
	}
	for genre, preset := range want {
		if got := PresetFor(genre); got != preset {
			t.Errorf("PresetFor(%v) = %+v, want %+v", genre, got, preset)
		}
	}
	if got := PresetFor(Genre(99)); got != want[GenreHipHop] {
		t.Errorf("PresetFor(Genre(99)) = %+v, want hip-hop fallback %+v", got, want[GenreHipHop])
	}
}

func TestGenresCoversAllPresets(t *testing.T) {
	seen := map[Genre]bool{}
	for _, genre := range Genres() {
		seen[genre] = true
		preset := PresetFor(genre)
		if preset.BPM < 20 || preset.BPM > 300 || preset.NumSteps < 1 || preset.NumSteps > 64 {
			t.Errorf("genre %v: preset %+v out of range", genre, preset)
		}
	}
	for genre := range map[Genre]bool{GenreHipHop: true, GenreBoomBap: true, GenreBreakcore: true, GenreDowntempo: true} {
		if !seen[genre] {
			t.Errorf("Genres() missing %v", genre)
		}
	}
}
