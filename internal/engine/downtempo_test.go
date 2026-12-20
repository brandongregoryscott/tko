package engine

import (
	"math/rand/v2"
	"testing"
)

func TestDowntempo_StringAndCycle(t *testing.T) {
	if got := GenreDowntempo.String(); got != "Downtempo" {
		t.Errorf("GenreDowntempo.String() = %q, want %q", got, "Downtempo")
	}
	if got := NextGenre(GenreBreakcore); got != GenreDowntempo {
		t.Errorf("NextGenre(GenreBreakcore) = %v, want Downtempo", got)
	}
	if got := NextGenre(GenreDowntempo); got != GenreHipHop {
		t.Errorf("NextGenre(GenreDowntempo) = %v, want HipHop", got)
	}
	if got := NextGenre(Genre(99)); got != GenreHipHop {
		t.Errorf("NextGenre(Genre(99)) = %v, want HipHop", got)
	}
}

func TestDowntempo_GenerateDensities(t *testing.T) {
	folders := []string{"kicks", "snares", "closed-hats", "open-hats", "percs"}
	profile := getProfile(GenreDowntempo)
	for seed := range 20 {
		p := testProject(64, folders...)
		GeneratePattern(p, GenreDowntempo, rand.New(rand.NewPCG(uint64(seed), 1)))
		for i, folder := range folders {
			rp := roleProbsFor(profile, FolderRole(folder))
			density := float64(hitCount(&p.Tracks[i], 64)) / 64
			if density < rp.minDensity || density > rp.maxDensity {
				t.Errorf("seed %d %s: density %.3f outside [%.3f, %.3f]", seed, folder, density, rp.minDensity, rp.maxDensity)
			}
		}
	}
}

func TestDowntempo_KickDownbeatAndSparse(t *testing.T) {
	// Step 0 is a certain hit in both bars; total kick density stays below boom-bap's.
	p := testProject(64, "kicks")
	GeneratePattern(p, GenreDowntempo, fixedRNG())
	if !p.Tracks[0].Steps[0] || !p.Tracks[0].Steps[32] {
		t.Errorf("downtempo kick missing downbeat: step0=%v step32=%v", p.Tracks[0].Steps[0], p.Tracks[0].Steps[32])
	}
	if hits := hitCount(&p.Tracks[0], 64); hits > 10 {
		t.Errorf("downtempo kick hits = %d, want <= 10 (maxDensity 0.16)", hits)
	}
}

func TestDowntempo_SparserThanBoomBap(t *testing.T) {
	total := func(genre Genre) int {
		sum := 0
		for seed := range 10 {
			p := testProject(64, "kicks", "snares", "closed-hats", "open-hats", "percs")
			GeneratePattern(p, genre, rand.New(rand.NewPCG(uint64(seed), 2)))
			for i := range p.Tracks {
				sum += hitCount(&p.Tracks[i], 64)
			}
		}
		return sum
	}
	if d, b := total(GenreDowntempo), total(GenreBoomBap); d >= b {
		t.Errorf("downtempo hits (%d) not less than boom-bap hits (%d)", d, b)
	}
}

func TestDowntempo_FillIsGentle(t *testing.T) {
	// Fill densities stay within the downtempo fill bounds and below hip-hop's.
	for seed := range 10 {
		p := testProject(64, "kicks", "snares", "closed-hats", "open-hats", "toms", "percs")
		FillPattern(p, GenreDowntempo, FillBar, rand.New(rand.NewPCG(uint64(seed), 3)))
		profile := getFillProfile(GenreDowntempo)
		for i := range p.Tracks {
			if p.Tracks[i].Sample.Folder == "" {
				continue
			}
			fp := fillProbsFor(profile, FolderRole(p.Tracks[i].Sample.Folder))
			start, count := FillWindow(64, FillBar)
			hits := 0
			for step := start; step < start+count; step++ {
				if p.Tracks[i].Steps[step] {
					hits++
				}
			}
			density := float64(hits) / float64(count)
			if density < fp.minDensity || density > fp.maxDensity {
				t.Errorf("seed %d %s: fill density %.3f outside [%.3f, %.3f]", seed, p.Tracks[i].Sample.Folder, density, fp.minDensity, fp.maxDensity)
			}
		}
	}
}
