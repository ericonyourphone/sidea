package ui

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ericonyourphone/sidea/app"
	"github.com/ericonyourphone/sidea/source"
)

// featureSource records playback calls in order.
type featureSource struct {
	stub
	calls                []string
	volumes              []int
	volumeErr, queueErr  error
	queueErrOnce         bool
	transferred          string
	contextURI, trackURI string
}

func (s *featureSource) GetArtist(_ context.Context, id string) (*source.ArtistPage, error) {
	return &source.ArtistPage{
		ID: id, Name: "An Artist",
		Tracks: []source.Track{{ID: "a", URI: "spotify:track:a", Name: "First"}, {ID: "b", Name: "Second"}, {ID: "c", Name: "Third"}},
		Albums: []source.ArtistAlbum{{ID: "album", Name: "An Album"}},
	}, nil
}

func (s *featureSource) PlayTrackDirect(_ context.Context, uri string) error {
	s.calls = append(s.calls, "play "+uri)
	return nil
}

func (s *featureSource) PlayTrack(_ context.Context, contextURI, trackURI string) error {
	s.contextURI, s.trackURI = contextURI, trackURI
	return nil
}

func (s *featureSource) AddToQueue(_ context.Context, id string) error {
	if err := s.queueErr; err != nil {
		if s.queueErrOnce {
			s.queueErr = nil
		}
		return err
	}
	s.calls = append(s.calls, "queue "+id)
	return nil
}

func (s *featureSource) SetVolume(_ context.Context, volume int) error {
	s.volumes = append(s.volumes, volume)
	return s.volumeErr
}

func (s *featureSource) Devices(context.Context) ([]source.Device, error) {
	return []source.Device{{ID: "local", Name: "sidea (test)"}}, nil
}

func (s *featureSource) TransferPlayback(_ context.Context, id string) error {
	s.transferred = id
	return nil
}

func update(t *testing.T, m Model, msg tea.Msg) (Model, tea.Cmd) {
	t.Helper()
	next, cmd := m.Update(msg)
	return next.(Model), cmd
}

func artistFixture(t *testing.T) (Model, *featureSource) {
	t.Helper()
	m, src := fixture(), &featureSource{}
	m.src = src
	m.browsing, m.loading = true, true
	m.collectionID = "artist:artist"
	m, _ = update(t, m, m.fetchCollection(0)())
	return m, src
}

func TestPlayTopSongsPlaysFirstAndQueuesRestInOrder(t *testing.T) {
	m, src := artistFixture(t)
	if len(m.rows) != 5 || !m.rows[0].topSongs {
		t.Fatalf("artist page does not start with Play Top Songs: %+v", m.rows)
	}
	m, cmd := send(m, "enter")
	if cmd == nil || !m.actionBusy {
		t.Fatal("Play Top Songs did not start")
	}
	if msg := cmd().(actionMsg); msg.err != nil {
		t.Fatal(msg.err)
	}
	// Exactly the songs: neither the row itself nor the album is queued.
	if want := []string{"play spotify:track:a", "queue b", "queue c"}; !reflect.DeepEqual(src.calls, want) {
		t.Fatalf("calls = %v, want %v", src.calls, want)
	}
}

func TestPlayTopSongsResumesAfterActivatingDevice(t *testing.T) {
	m, src := artistFixture(t)
	src.queueErr, src.queueErrOnce = source.ErrNoActiveDevice, true
	_, cmd := send(m, "enter")
	if msg := cmd().(actionMsg); msg.err != nil {
		t.Fatal(msg.err)
	}
	if want := []string{"play spotify:track:a", "queue b", "queue c"}; src.transferred != "local" || !reflect.DeepEqual(src.calls, want) {
		t.Fatalf("transferred to %q, calls = %v, want %v", src.transferred, src.calls, want)
	}
}

func TestPlayTopSongsQueueFailureIsVisible(t *testing.T) {
	m, src := artistFixture(t)
	src.queueErr = errors.New("queue refused")
	m, cmd := send(m, "enter")
	m, _ = update(t, m, cmd())
	if m.actionBusy || !strings.Contains(m.View(), "queue refused") {
		t.Fatal("queue failure was hidden")
	}
}

func TestPlayTopSongsRowFitsTerminal(t *testing.T) {
	for _, w := range []int{60, 100, 140} {
		m, _ := artistFixture(t)
		m.width = w
		out := m.View()
		if !strings.Contains(out, "Play Top Songs") {
			t.Errorf("width %d: row is missing:\n%s", w, out)
		}
		for _, line := range strings.Split(out, "\n") {
			if lipgloss.Width(line) != w {
				t.Errorf("width %d: line is %d wide: %q", w, lipgloss.Width(line), line)
			}
		}
	}
}

func TestArtistSongPlaysDirectly(t *testing.T) {
	m, src := artistFixture(t)
	m.rowIndex = 2
	_, cmd := send(m, "enter")
	if msg := cmd().(actionMsg); msg.err != nil {
		t.Fatal(msg.err)
	}
	if want := []string{"play spotify:track:b"}; src.contextURI != "" || !reflect.DeepEqual(src.calls, want) {
		t.Fatalf("context = %q, calls = %v, want only %v", src.contextURI, src.calls, want)
	}
}

// launched is a model as main starts it: no fixture may skip the volume code.
func launched() (Model, *featureSource) {
	src := &featureSource{}
	return NewModel(src, app.Options{PlayerName: "sidea (test)"}), src
}

func playing(volume int) stateMsg {
	return stateMsg{state: &source.PlaybackState{Track: &source.Track{ID: "x", Name: "X"}, Volume: volume}}
}

func TestStartupVolumeIsSetOnce(t *testing.T) {
	m, src := launched()
	m, cmd := update(t, m, stateMsg{})
	if cmd != nil {
		t.Fatal("acted with nothing playing")
	}
	m, cmd = update(t, m, playing(35))
	if cmd == nil {
		t.Fatal("first playback did not set the volume")
	}
	m, _ = update(t, m, cmd())
	if m.actionBusy {
		t.Fatal("controls stayed busy")
	}
	m, cmd = update(t, m, playing(35))
	if cmd != nil || m.volume != 35 {
		t.Fatal("a later poll changed the volume again")
	}
	if !reflect.DeepEqual(src.volumes, []int{100}) {
		t.Fatalf("SetVolume calls = %v, want [100]", src.volumes)
	}
}

func TestStartupVolumeAlreadyFullSendsNothing(t *testing.T) {
	m, _ := launched()
	m, cmd := update(t, m, playing(100))
	if cmd != nil || m.actionBusy {
		t.Fatal("sent a needless volume change")
	}
	if _, cmd = update(t, m, playing(40)); cmd != nil {
		t.Fatal("overrode a volume changed after launch")
	}
}

func TestStartupVolumeWaitsForPendingAction(t *testing.T) {
	m, _ := launched()
	m.actionBusy = true
	m, cmd := update(t, m, playing(35))
	if cmd != nil {
		t.Fatal("volume was sent during another action")
	}
	m.actionBusy = false
	if _, cmd = update(t, m, playing(35)); cmd == nil {
		t.Fatal("volume was dropped instead of postponed")
	}
}

func TestStartupVolumeYieldsToListener(t *testing.T) {
	m, src := launched()
	m, cmd := send(m, "-")
	m, _ = update(t, m, cmd())
	if _, cmd = update(t, m, playing(95)); cmd != nil {
		t.Fatal("startup volume overrode the listener")
	}
	if !reflect.DeepEqual(src.volumes, []int{95}) {
		t.Fatalf("SetVolume calls = %v, want [95]", src.volumes)
	}
}

func TestStartupVolumeSurvivesIgnoredKey(t *testing.T) {
	m, _ := launched()
	m.actionBusy = true
	m, cmd := send(m, "-")
	if cmd != nil {
		t.Fatal("volume key was sent during another action")
	}
	m.actionBusy = false
	if _, cmd = update(t, m, playing(35)); cmd == nil {
		t.Fatal("an ignored key cancelled the startup volume")
	}
}

func TestStartupVolumeFailureIsVisibleAndMovesNothing(t *testing.T) {
	m, src := launched()
	m.width, m.height = 140, 30
	src.volumeErr = source.ErrNoActiveDevice
	m, cmd := update(t, m, playing(35))
	m, _ = update(t, m, cmd())
	if src.transferred != "" {
		t.Fatal("startup moved playback to another device")
	}
	if m.actionBusy || m.notice != source.ErrNoActiveDevice.Error() {
		t.Fatalf("busy = %v, notice = %q", m.actionBusy, m.notice)
	}
}

func TestMoveUpAndWheelUpReturnPaginationCmd(t *testing.T) {
	cases := []struct {
		name string
		rows int
		msg  tea.Msg
	}{
		{"up", 10, tea.KeyMsg{Type: tea.KeyUp}},
		{"pgup", 4, tea.KeyMsg{Type: tea.KeyPgUp}},
		{"wheel up", 10, tea.MouseMsg{Action: tea.MouseActionPress, Button: tea.MouseButtonWheelUp, X: 90, Y: 10}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m, _ := launched()
			m.width, m.height = 140, 30
			m.browsing = true
			m.collectionID = "playlist:p1"
			m.rows = make([]row, tc.rows)
			for i := range m.rows {
				m.rows[i] = row{track: source.Track{ID: "t", Name: "Song"}}
			}
			m.total = 50
			m.rowIndex = tc.rows - 1
			m, cmd := update(t, m, tc.msg)
			if !m.loading || cmd == nil {
				t.Fatalf("loading = %v, cmd nil = %v; expected pagination cmd when moving inside last 5 rows", m.loading, cmd == nil)
			}
		})
	}
}

func TestUpdateMsgSetsNewVersion(t *testing.T) {
	m, _ := launched()
	m, _ = update(t, m, updateMsg{version: "0.2.0"})
	if m.NewVersion() != "0.2.0" {
		t.Fatalf("NewVersion() = %q, want 0.2.0", m.NewVersion())
	}
	if !strings.Contains(m.notice, "0.2.0") {
		t.Fatalf("notice = %q, want version mention", m.notice)
	}
}

func TestHelpAndDeviceViewsFitMinimumHeight(t *testing.T) {
	m, _ := launched()
	m.width, m.height = 60, 20
	if got := m.helpView(); !strings.Contains(got, "Close help") {
		t.Fatalf("help view clipped Close help at 60x20:\n%s", got)
	}
	for i := 0; i < 25; i++ {
		m.devices = append(m.devices, source.Device{ID: "d", Name: "Device " + string(rune('A'+i))})
	}
	m.deviceIndex = 24
	if got := m.deviceView(); !strings.Contains(got, "Device Y") {
		t.Fatalf("device view did not scroll to selected device:\n%s", got)
	}
}

func TestCooldownBlocksDevicesAndAlbumOpen(t *testing.T) {
	m, _ := launched()
	m.cooldown = time.Now().Add(time.Minute)
	if _, cmd := send(m, "D"); cmd != nil {
		t.Fatal("D bypassed rate-limit cooldown")
	}
	m.browsing = true
	m.rows = []row{{albumID: "alb1", track: source.Track{Name: "Album"}}}
	if cmd := m.openRow(); cmd != nil {
		t.Fatal("album open bypassed rate-limit cooldown")
	}
}
