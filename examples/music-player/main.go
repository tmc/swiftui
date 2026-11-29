//go:build darwin && arm64

// Command music-player demonstrates a rich music player UI with playlist
// navigation, now-playing view, and audio visualizer using pure-Go SwiftUI.
package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"sync"
	"sync/atomic"
	"time"

	"github.com/tmc/swiftui"
)

type track struct {
	title    string
	artist   string
	album    string
	duration int
	genre    string
}

type playlist struct {
	name   string
	tracks []track
}

type queuedTrack struct {
	playlist int
	track    int
}

var playlists = []playlist{
	{
		name: "Favorites",
		tracks: []track{
			{"Midnight City", "M83", "Hurry Up, We're Dreaming", 244, "Electronic"},
			{"Starlight", "Muse", "Black Holes and Revelations", 240, "Rock"},
			{"Digital Love", "Daft Punk", "Discovery", 301, "Electronic"},
		},
	},
	{
		name: "Chill",
		tracks: []track{
			{"Intro", "The xx", "xx", 128, "Indie"},
			{"Midnight", "Coldplay", "Ghost Stories", 293, "Pop"},
			{"Holocene", "Bon Iver", "Bon Iver", 337, "Folk"},
			{"Re: Stacks", "Bon Iver", "For Emma, Forever Ago", 378, "Folk"},
		},
	},
	{
		name: "Workout",
		tracks: []track{
			{"Stronger", "Kanye West", "Graduation", 312, "Hip-Hop"},
			{"Lose Yourself", "Eminem", "8 Mile", 326, "Hip-Hop"},
			{"Eye of the Tiger", "Survivor", "Eye of the Tiger", 245, "Rock"},
		},
	},
}

func formatDuration(secs int) string { return fmt.Sprintf("%d:%02d", secs/60, secs%60) }

func allTracks(pl int) []track {
	if pl < 0 || pl >= len(playlists) {
		return nil
	}
	return playlists[pl].tracks
}

func trackInfo(pl, ti int) (track, bool) {
	tracks := allTracks(pl)
	if ti < 0 || ti >= len(tracks) {
		return track{}, false
	}
	return tracks[ti], true
}

func playbackKey(pl, ti int) int {
	if pl < 0 || ti < 0 {
		return -1
	}
	return pl<<16 | ti
}

type musicPlayerApp struct {
	mu              sync.Mutex
	currentPlaylist int
	currentTrack    int
	queue           []queuedTrack

	trackState        *swiftui.State[int]
	playingState      *swiftui.State[bool]
	shuffleState      *swiftui.State[bool]
	repeatState       *swiftui.State[bool]
	positionState     *swiftui.State[float64]
	sheetState        *swiftui.State[bool]
	queuePopoverState *swiftui.State[bool]
	volumeState       *swiftui.State[float64]
	vizBars           [8]*swiftui.State[float64]
	vizTick           *swiftui.State[int]
	queueCount        *swiftui.State[int]
}

func newMusicPlayerApp() *musicPlayerApp {
	app := &musicPlayerApp{
		trackState:        swiftui.NewState(-1),
		playingState:      swiftui.NewState(false),
		shuffleState:      swiftui.NewState(false),
		repeatState:       swiftui.NewState(false),
		positionState:     swiftui.NewState(0.0),
		sheetState:        swiftui.NewState(false),
		queuePopoverState: swiftui.NewState(false),
		volumeState:       swiftui.NewState(75.0),
		vizTick:           swiftui.NewState(0),
		queueCount:        swiftui.NewState(0),
	}
	for i := range app.vizBars {
		app.vizBars[i] = swiftui.NewState(0.05)
	}
	app.currentPlaylist = 0
	app.currentTrack = 0
	for j := 1; j < len(playlists[0].tracks); j++ {
		app.queue = append(app.queue, queuedTrack{playlist: 0, track: j})
	}
	app.trackState.Set(playbackKey(0, 0))
	app.queueCount.Set(len(app.queue))
	return app
}

func (a *musicPlayerApp) currentTrackInfo() (track, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return trackInfo(a.currentPlaylist, a.currentTrack)
}

func (a *musicPlayerApp) currentTrackLabel() string {
	t, ok := a.currentTrackInfo()
	if !ok {
		return "None"
	}
	return t.title
}

func (a *musicPlayerApp) advanceTrackLocked() bool {
	if a.repeatState.Get() {
		return true
	}
	if len(a.queue) > 0 {
		next := a.queue[0]
		a.queue = a.queue[1:]
		a.currentPlaylist = next.playlist
		a.currentTrack = next.track
		return true
	}
	tracks := allTracks(a.currentPlaylist)
	if len(tracks) == 0 {
		return false
	}
	if a.shuffleState.Get() && len(tracks) > 1 {
		next := a.currentTrack
		for next == a.currentTrack {
			next = rand.IntN(len(tracks))
		}
		a.currentTrack = next
		return true
	}
	next := a.currentTrack + 1
	if next < len(tracks) {
		a.currentTrack = next
		return true
	}
	return false
}

func (a *musicPlayerApp) startBackgroundLoops() func() {
	stop := make(chan struct{})

	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				if !a.playingState.Get() {
					continue
				}
				pos := a.positionState.Get() + 1
				t, ok := a.currentTrackInfo()
				if !ok {
					continue
				}
				if pos >= float64(t.duration) {
					a.mu.Lock()
					advanced := a.advanceTrackLocked()
					cp, ct, qc := a.currentPlaylist, a.currentTrack, len(a.queue)
					a.mu.Unlock()
					if advanced {
						a.positionState.Set(0)
						a.trackState.Set(playbackKey(cp, ct))
						a.queueCount.Set(qc)
					} else {
						a.playingState.Set(false)
						a.positionState.Set(0)
					}
					continue
				}
				a.positionState.Set(pos)
			}
		}
	}()

	var vizTicks atomic.Int64
	go func() {
		ticker := time.NewTicker(200 * time.Millisecond)
		defer ticker.Stop()
		barsActive := false
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				active := a.playingState.Get() && a.sheetState.Get()
				if !active {
					if barsActive {
						for i := range a.vizBars {
							a.vizBars[i].Set(0.05)
						}
						a.vizTick.Set(int(vizTicks.Add(1)))
						barsActive = false
					}
					continue
				}
				for i := range a.vizBars {
					a.vizBars[i].Set(0.1 + rand.Float64()*0.9)
				}
				a.vizTick.Set(int(vizTicks.Add(1)))
				barsActive = true
			}
		}
	}()

	return func() { close(stop) }
}

func (a *musicPlayerApp) selectTrack(pl, ti int) {
	a.mu.Lock()
	a.currentPlaylist = pl
	a.currentTrack = ti
	a.queue = nil
	tracks := allTracks(pl)
	for j := ti + 1; j < len(tracks); j++ {
		a.queue = append(a.queue, queuedTrack{playlist: pl, track: j})
	}
	qc := len(a.queue)
	a.mu.Unlock()
	a.positionState.Set(0)
	a.trackState.Set(playbackKey(pl, ti))
	a.playingState.Set(true)
	a.sheetState.Set(true)
	a.queueCount.Set(qc)
}

func (a *musicPlayerApp) togglePlay() { swiftui.ToggleState(a.playingState) }

func (a *musicPlayerApp) prevTrack() {
	a.mu.Lock()
	if a.currentPlaylist >= 0 && a.currentTrack > 0 {
		a.currentTrack--
	}
	cp, ct := a.currentPlaylist, a.currentTrack
	a.mu.Unlock()
	a.positionState.Set(0)
	a.trackState.Set(playbackKey(cp, ct))
}

func (a *musicPlayerApp) nextTrack() {
	a.mu.Lock()
	advanced := a.advanceTrackLocked()
	cp, ct, qc := a.currentPlaylist, a.currentTrack, len(a.queue)
	a.mu.Unlock()
	if advanced {
		a.positionState.Set(0)
		a.trackState.Set(playbackKey(cp, ct))
		a.queueCount.Set(qc)
	}
}

func (a *musicPlayerApp) addToQueue(pl, ti int) {
	a.mu.Lock()
	a.queue = append(a.queue, queuedTrack{playlist: pl, track: ti})
	qc := len(a.queue)
	a.mu.Unlock()
	a.queueCount.Set(qc)
}

func (a *musicPlayerApp) root() swiftui.View {
	var playlistCards []swiftui.Viewable
	for pi, pl := range playlists {
		pi, pl := pi, pl
		lead := pl.tracks[0]
		playlistCards = append(playlistCards,
			swiftui.GroupBox(pl.name,
				swiftui.VStack(
					infoLine("Tracks", fmt.Sprintf("%d", len(pl.tracks))),
					infoLine("Lead", lead.title),
					infoLine("Style", lead.genre),
					swiftui.HStack(
						swiftui.Button("Play", func() { a.selectTrack(pi, 0) }).ButtonStyle(swiftui.ButtonStyleBorderedProminent),
						swiftui.Button("Queue All", func() {
							for ti := range pl.tracks {
								a.addToQueue(pi, ti)
							}
						}).ButtonStyle(swiftui.ButtonStyleBordered),
					).Spacing(8),
				).Spacing(8).Padding(10),
			).FillWidth(),
		)
	}

	visualizer := func() swiftui.View {
		var bars []swiftui.Viewable
		for i := range a.vizBars {
			i := i
			bars = append(bars, swiftui.DynamicView(a.vizTick, func(_ int) swiftui.View {
				h := max(a.vizBars[i].Get()*80, 4)
				return swiftui.RoundedRectangle(3).
					ForegroundStyle(swiftui.ColorRGBA(0.3, 0.7, 1.0, 0.8)).
					FrameSize(16, h)
			}))
		}
		return swiftui.HStack(bars...).Spacing(4).Frame(swiftui.FrameOptions{Height: 80, Alignment: swiftui.AlignBottom})
	}

	sheetContent := swiftui.DynamicView(a.trackState, func(_ int) swiftui.View {
		t, ok := a.currentTrackInfo()
		if !ok {
			return swiftui.VStack(
				swiftui.Text("No track selected"),
				swiftui.Button("Done", func() { a.sheetState.Set(false) }).
					KeyboardShortcut(swiftui.KeyEscape, swiftui.ModifierNone),
			).Padding(24)
		}
		return swiftui.VStack(
			swiftui.HStack(
				swiftui.Text("Now Playing").Font(swiftui.FontHeadline),
				swiftui.Spacer(),
				swiftui.Button("Done", func() { a.sheetState.Set(false) }).
					ButtonStyle(swiftui.ButtonStyleBordered).
					KeyboardShortcut(swiftui.KeyEscape, swiftui.ModifierNone),
			),
			swiftui.Spacer(),
			swiftui.ZStack(
				swiftui.RoundedRectangle(20).
					ForegroundStyle(swiftui.ColorRGBA(0.15, 0.15, 0.3, 1.0)).
					FrameSize(200, 200).
					Shadow(swiftui.ColorRGBA(0, 0, 0, 0.3), 10, 0, 5),
				swiftui.ImageSystem("music.note").
					ForegroundStyle(swiftui.ColorRGBA(1, 1, 1, 0.4)).
					ImageScale(swiftui.ImageScaleLarge),
			),
			swiftui.Text(t.title).Font(swiftui.FontTitle2).FontWeight(swiftui.WeightBold),
			swiftui.Text(t.artist).Font(swiftui.FontBody).ForegroundStyleNamed("secondary"),
			swiftui.Text(t.album).Font(swiftui.FontCaption).ForegroundStyleNamed("secondary"),
			visualizer(),
			swiftui.Slider("", a.positionState.Binding(), 0, float64(t.duration)),
			swiftui.HStack(
				swiftui.DynamicView(a.positionState, func(pos float64) swiftui.View {
					return swiftui.Text(formatDuration(int(pos))).Font(swiftui.FontCaption).ForegroundStyleNamed("secondary")
				}),
				swiftui.Spacer(),
				swiftui.Text(formatDuration(t.duration)).Font(swiftui.FontCaption).ForegroundStyleNamed("secondary"),
			),
			swiftui.HStack(
				swiftui.DynamicView(a.shuffleState, func(on bool) swiftui.View {
					img := swiftui.ImageSystem("shuffle").View
					if on {
						img = img.ForegroundStyle(swiftui.ColorRGBA(0.3, 0.7, 1.0, 1.0))
					} else {
						img = img.ForegroundStyleNamed("secondary")
					}
					return swiftui.ButtonView(img, func() { swiftui.ToggleState(a.shuffleState) }).Help("Toggle shuffle")
				}),
				swiftui.ButtonView(swiftui.ImageSystem("backward.fill").ImageScale(swiftui.ImageScaleLarge), a.prevTrack),
				swiftui.DynamicView(a.playingState, func(playing bool) swiftui.View {
					icon := "play.fill"
					if playing {
						icon = "pause.fill"
					}
					return swiftui.ButtonView(swiftui.ImageSystem(icon).ImageScale(swiftui.ImageScaleLarge).Font(swiftui.FontTitle), a.togglePlay)
				}),
				swiftui.ButtonView(swiftui.ImageSystem("forward.fill").ImageScale(swiftui.ImageScaleLarge), a.nextTrack),
				swiftui.DynamicView(a.repeatState, func(on bool) swiftui.View {
					img := swiftui.ImageSystem("repeat").View
					if on {
						img = img.ForegroundStyle(swiftui.ColorRGBA(0.3, 0.7, 1.0, 1.0))
					} else {
						img = img.ForegroundStyleNamed("secondary")
					}
					return swiftui.ButtonView(img, func() { swiftui.ToggleState(a.repeatState) }).Help("Toggle repeat")
				}),
			).Spacing(24),
			swiftui.HStack(
				swiftui.ImageSystem("speaker.fill").ForegroundStyleNamed("secondary").ImageScale(swiftui.ImageScaleSmall),
				swiftui.Slider("", a.volumeState.Binding(), 0, 100),
				swiftui.ImageSystem("speaker.wave.3.fill").ForegroundStyleNamed("secondary").ImageScale(swiftui.ImageScaleSmall),
			).Spacing(8),
			swiftui.Spacer(),
		).Spacing(12).Padding(24).BackgroundStyle(swiftui.BackgroundUltraThinMaterial)
	})

	queuePopover := swiftui.DynamicView(a.queueCount, func(_ int) swiftui.View {
		a.mu.Lock()
		q := make([]queuedTrack, len(a.queue))
		copy(q, a.queue)
		a.mu.Unlock()
		if len(q) == 0 {
			return swiftui.Text("Queue empty").Font(swiftui.FontCaption).ForegroundStyleNamed("secondary").Padding(12)
		}
		var rows []swiftui.Viewable
		for i := range min(len(q), 3) {
			entry := q[i]
			t, ok := trackInfo(entry.playlist, entry.track)
			if !ok {
				continue
			}
			subtitle := t.artist
			if entry.playlist >= 0 && entry.playlist < len(playlists) {
				subtitle = fmt.Sprintf("%s • %s", t.artist, playlists[entry.playlist].name)
			}
			rows = append(rows, swiftui.HStack(
				swiftui.Text(t.title).Font(swiftui.FontCaption),
				swiftui.Spacer(),
				swiftui.Text(subtitle).Font(swiftui.FontCaption).ForegroundStyleNamed("secondary"),
			).Padding(4))
		}
		return swiftui.VStack(rows...).Spacing(2).Padding(12).FrameWidth(250)
	})

	browseContent := swiftui.ScrollView(
		swiftui.VStack(
			swiftui.HStack(
				swiftui.VStack(
					swiftui.HStack(
						swiftui.Text("Browse").Font(swiftui.FontTitle).FontWeight(swiftui.WeightBold),
						swiftui.Spacer(),
					),
					swiftui.HStack(
						swiftui.Text("A compact music surface with playlists, queue context, and a persistent now-playing bar.").
							Font(swiftui.FontCallout).ForegroundStyleNamed("secondary"),
						swiftui.Spacer(),
					),
				).Spacing(4).FillWidth(),
			),
			swiftui.DynamicView(a.trackState, func(_ int) swiftui.View {
				t, ok := a.currentTrackInfo()
				if !ok {
					return swiftui.Empty()
				}
				return swiftui.HStack(
					swiftui.ZStack(
						swiftui.RoundedRectangle(18).ForegroundStyle(swiftui.ColorRGBA(0.15, 0.18, 0.28, 1.0)).FrameSize(150, 150),
						swiftui.ImageSystem("music.note.list").ForegroundStyle(swiftui.ColorRGBA(0.35, 0.65, 1.0, 1.0)).ImageScale(swiftui.ImageScaleLarge),
					),
					swiftui.VStack(
						swiftui.HStack(swiftui.Text("Current Selection").Font(swiftui.FontCaption).ForegroundStyleNamed("secondary"), swiftui.Spacer()),
						swiftui.HStack(swiftui.Text(t.title).Font(swiftui.FontTitle2).FontWeight(swiftui.WeightBold), swiftui.Spacer()),
						swiftui.HStack(swiftui.Text(t.artist+" • "+t.album).Font(swiftui.FontBody).ForegroundStyleNamed("secondary"), swiftui.Spacer()),
						swiftui.HStack(musicBadge("Genre", t.genre), musicBadge("Length", formatDuration(t.duration))).Spacing(12),
						swiftui.HStack(
							swiftui.Button("Play", func() {
								a.playingState.Set(true)
								a.sheetState.Set(true)
							}).ButtonStyle(swiftui.ButtonStyleBorderedProminent),
							swiftui.Button("Open Queue", func() {
								a.queuePopoverState.Set(true)
							}).ButtonStyle(swiftui.ButtonStyleBordered),
						).Spacing(8),
					).Spacing(8).FillWidth(),
				).Spacing(16).Padding(14).BackgroundStyle(swiftui.BackgroundRegularMaterial).CornerRadius(16)
			}),
			swiftui.HStack(
				musicStatCard("Playlists", fmt.Sprintf("%d", len(playlists)), "Collections"),
				swiftui.DynamicView(a.queueCount, func(q int) swiftui.View {
					return musicStatCard("Queue", fmt.Sprintf("%d", q), "Up next")
				}),
				swiftui.DynamicView(a.volumeState, func(v float64) swiftui.View {
					return musicStatCard("Volume", fmt.Sprintf("%.0f%%", v), "Output")
				}),
			).Spacing(12),
			swiftui.HStack(
				swiftui.GroupBox("Up Next",
					swiftui.DynamicView(a.queueCount, func(_ int) swiftui.View {
						a.mu.Lock()
						q := make([]queuedTrack, len(a.queue))
						copy(q, a.queue)
						a.mu.Unlock()
						if len(q) == 0 {
							return swiftui.Text("Queue empty").Font(swiftui.FontCaption).ForegroundStyleNamed("secondary").Padding(10)
						}
						rows := make([]swiftui.Viewable, 0, min(len(q), 4))
						for i := range min(len(q), 4) {
							t, ok := trackInfo(q[i].playlist, q[i].track)
							if !ok {
								continue
							}
							rows = append(rows, swiftui.HStack(
								swiftui.Text(t.title),
								swiftui.Spacer(),
								swiftui.Text(t.artist).Font(swiftui.FontCaption).ForegroundStyleNamed("secondary"),
							))
						}
						return swiftui.VStack(rows...).Spacing(8).Padding(10)
					}),
				).FillWidth(),
				swiftui.GroupBox("Playback",
					swiftui.VStack(
						swiftui.DynamicView(a.playingState, func(playing bool) swiftui.View {
							return infoLine("State", playbackStateLabel(playing))
						}),
						swiftui.DynamicView(a.trackState, func(_ int) swiftui.View {
							return infoLine("Current", a.currentTrackLabel())
						}),
						infoLine("Visualizer", "8 animated bars"),
						infoLine("Sheet", "Detailed now-playing surface"),
					).Spacing(10).Padding(10),
				).FillWidth(),
			).Spacing(12),
			swiftui.HStack(playlistCards...).Spacing(12),
		).Spacing(16).Padding(20),
	)

	nowPlayingBar := swiftui.DynamicView(a.trackState, func(_ int) swiftui.View {
		t, ok := a.currentTrackInfo()
		if !ok {
			return swiftui.Empty()
		}
		return swiftui.VStack(
			swiftui.Divider(),
			swiftui.HStack(
				swiftui.ButtonView(swiftui.ImageSystem("music.note").ForegroundStyle(swiftui.ColorRGBA(0.3, 0.7, 1.0, 1.0)), func() {
					a.sheetState.Set(true)
				}),
				swiftui.VStack(
					swiftui.Text(t.title).Font(swiftui.FontCaption).FontWeight(swiftui.WeightSemibold),
					swiftui.Text(t.artist).Font(swiftui.FontCaption2).ForegroundStyleNamed("secondary"),
				),
				swiftui.Spacer(),
				swiftui.DynamicView(a.playingState, func(playing bool) swiftui.View {
					icon := "play.fill"
					if playing {
						icon = "pause.fill"
					}
					return swiftui.ButtonView(swiftui.ImageSystem(icon), a.togglePlay)
				}),
				swiftui.ButtonView(swiftui.ImageSystem("list.bullet"), func() {
					swiftui.ToggleState(a.queuePopoverState)
				}).Popover(a.queuePopoverState.Binding(), queuePopover),
			).Padding(8),
			swiftui.DynamicView(a.positionState, func(pos float64) swiftui.View {
				dur := float64(max(t.duration, 1))
				return swiftui.ProgressViewValue(min(pos, dur), dur).Tint(swiftui.ColorRGBA(0.3, 0.7, 1.0, 1.0))
			}),
		).View
	})

	return swiftui.VStack(
		browseContent,
		nowPlayingBar,
	).Sheet(a.sheetState.Binding(), sheetContent)
}

func main() {
	app := newMusicPlayerApp()
	stop := app.startBackgroundLoops()
	defer stop()

	swiftui.Main(func() {
		if err := swiftui.Run(swiftui.App{StandardMenus: true, Windows: []swiftui.WindowConfig{{
			Title:  "Music Player",
			Width:  600,
			Height: 760,
			Root:   app.root(),
		}}}); err != nil {
			log.Fatal(err)
		}
	})
}

func musicBadge(label, value string) swiftui.View {
	return swiftui.VStack(
		swiftui.Text(label).Font(swiftui.FontCaption2).ForegroundStyleNamed("secondary"),
		swiftui.Text(value).Font(swiftui.FontCaption).FontWeight(swiftui.WeightSemibold),
	).Spacing(2).Padding(8).
		BackgroundColor(swiftui.ColorRGBA(1, 1, 1, 0.05)).
		CornerRadius(8).
		AccessibilityLabel(label).
		AccessibilityValue(value)
}

func musicStatCard(label, value, note string) swiftui.View {
	return swiftui.VStack(
		swiftui.HStack(swiftui.Text(label).Font(swiftui.FontCaption).ForegroundStyleNamed("secondary"), swiftui.Spacer()),
		swiftui.HStack(swiftui.Text(value).Font(swiftui.FontTitle2).FontWeight(swiftui.WeightBold), swiftui.Spacer()),
		swiftui.HStack(swiftui.Text(note).Font(swiftui.FontCaption2).ForegroundStyleNamed("tertiary"), swiftui.Spacer()),
	).Spacing(6).Padding(12).
		BackgroundStyle(swiftui.BackgroundRegularMaterial).
		CornerRadius(10).
		AccessibilityLabel(label).
		AccessibilityValue(fmt.Sprintf("%s, %s", value, note))
}

func playbackStateLabel(playing bool) string {
	if playing {
		return "Playing"
	}
	return "Paused"
}

func infoLine(label, value string) swiftui.View {
	return swiftui.HStack(
		swiftui.Text(label).ForegroundStyleNamed("secondary"),
		swiftui.Spacer(),
		swiftui.Text(value).Font(swiftui.FontCaption).FontWeight(swiftui.WeightMedium),
	).AccessibilityLabel(label).
		AccessibilityValue(value)
}
