package ui

import (
	"fmt"
	"time"

	"github.com/brandongregoryscott/tko/internal/audio"

	tea "github.com/charmbracelet/bubbletea"
)

// Init initializes the model and returns the initial command.
func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{tea.EnterAltScreen, tea.HideCursor}
	if m.grid != nil {
		cmds = append(cmds, m.startGridCmd())
	}
	if !m.audioReady && m.samplesRoot != "" {
		if m.selectedPack != "" {
			cmds = append(cmds, m.startLibraryLoad())
		} else {
			cmds = append(cmds, m.scanPacks())
		}
	}
	return tea.Batch(cmds...)
}

// startGridCmd returns a command that starts grid discovery.
// It runs after the Bubble Tea event loop has started, so p.Send()
// from background goroutines won't block.
func (m Model) startGridCmd() tea.Cmd {
	return func() tea.Msg {
		port, err := m.grid.Start()
		if err != nil {
			return StatusMsg("Grid error: " + err.Error())
		}
		return StatusMsg(fmt.Sprintf("Grid listening on port %d", port))
	}
}

// scanPacks returns a command that lists packs under samplesRoot (counts
// only, no decoding) and reports them via PackListMsg.
func (m Model) scanPacks() tea.Cmd {
	return func() tea.Msg {
		packs, err := audio.ScanPacks(m.samplesRoot)
		return PackListMsg{Packs: packs, Err: err}
	}
}

// startLibraryLoad returns a command that loads samples in the background,
// sending progress messages via libSender and a final LibraryLoadedMsg or
// LibraryLoadErrorMsg when done.
func (m *Model) startLibraryLoad() tea.Cmd {
	return func() tea.Msg {
		go func() {
			var lib *audio.Library
			var err error
			progress := func(p audio.LoadProgress) {
				m.libSender(LibraryLoadProgressMsg(p))
			}
			if m.selectedPack != "" {
				lib, err = audio.NewLibraryForPackWithProgress(m.samplesRoot, m.selectedPack, m.sampleRate, progress)
			} else {
				lib, err = audio.NewLibraryWithProgress(m.samplesRoot, m.sampleRate, progress)
			}
			if err != nil {
				m.libSender(LibraryLoadErrorMsg{Err: err})
				return
			}
			player := audio.NewPlayer(lib)
			m.libSender(LibraryLoadedMsg{Lib: lib, Player: player})
		}()
		return nil
	}
}

// scheduleTick schedules the next tick based on the current BPM and swing.
func (m Model) scheduleTick() tea.Cmd {
	dur := m.sequencer.TickDuration(m.sequencer.Position)
	return tea.Tick(dur, func(t time.Time) tea.Msg {
		return TickMsg{}
	})
}
