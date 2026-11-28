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

var (
	mu              sync.Mutex
	currentPlaylist int
	currentTrack    int
	queue           []queuedTrack
)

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

func currentTrackInfo() (track, bool) {
	mu.Lock()
	defer mu.Unlock()
	return trackInfo(currentPlaylist, currentTrack)
}

func main() {
	trackState := swiftui.NewState(-1)
	playingState := swiftui.NewState(false)
	positionState := swiftui.NewState(0.0)
	sheetState := swiftui.NewState(false)
	queuePopoverState := swiftui.NewState(false)
	volumeState := swiftui.NewState(75.0)
	var vizBars [8]*swiftui.State[float64]
	for i := range vizBars {
		vizBars[i] = swiftui.NewState(0.1)
	}
	vizTick := swiftui.NewState(0)
	queueCount := swiftui.NewState(0)

	mu.Lock()
	currentPlaylist = 0
	currentTrack = 0
	for j := 1; j < len(playlists[0].tracks); j++ {
		queue = append(queue, queuedTrack{playlist: 0, track: j})
	}
	initialQueue := len(queue)
	mu.Unlock()
	trackState.Set(playbackKey(0, 0))
	queueCount.Set(initialQueue)

	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for range ticker.C {
			if !playingState.Get() {
				continue
			}
			pos := positionState.Get() + 1
			t, ok := currentTrackInfo()
			if !ok {
				continue
			}
			if pos >= float64(t.duration) {
				mu.Lock()
				advanced := false
				if len(queue) > 0 {
					next := queue[0]
					queue = queue[1:]
					currentPlaylist = next.playlist
					currentTrack = next.track
					advanced = true
				} else if currentPlaylist >= 0 {
					next := currentTrack + 1
					if next < len(allTracks(currentPlaylist)) {
						currentTrack = next
						advanced = true
					}
				}
				cp, ct, qc := currentPlaylist, currentTrack, len(queue)
				mu.Unlock()
				if advanced {
					positionState.Set(0)
					trackState.Set(playbackKey(cp, ct))
					queueCount.Set(qc)
				} else {
					playingState.Set(false)
					positionState.Set(0)
				}
				continue
			}
			positionState.Set(pos)
		}
	}()

	var vizTicks atomic.Int64
	go func() {
		ticker := time.NewTicker(200 * time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			if !playingState.Get() {
				for i := range vizBars {
					vizBars[i].Set(0.05)
				}
			} else {
				for i := range vizBars {
					vizBars[i].Set(0.1 + rand.Float64()*0.9)
				}
			}
			vizTick.Set(int(vizTicks.Add(1)))
		}
	}()

	selectTrack := func(pl, ti int) {
		mu.Lock()
		currentPlaylist = pl
		currentTrack = ti
		queue = nil
		tracks := allTracks(pl)
		for j := ti + 1; j < len(tracks); j++ {
			queue = append(queue, queuedTrack{playlist: pl, track: j})
		}
		qc := len(queue)
		mu.Unlock()
		positionState.Set(0)
		trackState.Set(playbackKey(pl, ti))
		playingState.Set(true)
		sheetState.Set(true)
		queueCount.Set(qc)
	}

	togglePlay := func() { playingState.Update(func(v bool) bool { return !v }) }

	prevTrack := func() {
		mu.Lock()
		if currentPlaylist >= 0 && currentTrack > 0 {
			currentTrack--
		}
		cp, ct := currentPlaylist, currentTrack
		mu.Unlock()
		positionState.Set(0)
		trackState.Set(playbackKey(cp, ct))
	}

	nextTrack := func() {
		mu.Lock()
		advanced := false
		if len(queue) > 0 {
			next := queue[0]
			queue = queue[1:]
			currentPlaylist = next.playlist
			currentTrack = next.track
			advanced = true
		} else if currentPlaylist >= 0 {
			next := currentTrack + 1
			if next < len(allTracks(currentPlaylist)) {
				currentTrack = next
				advanced = true
			}
		}
		cp, ct, qc := currentPlaylist, currentTrack, len(queue)
		mu.Unlock()
		if advanced {
			positionState.Set(0)
			trackState.Set(playbackKey(cp, ct))
			queueCount.Set(qc)
		}
	}

	addToQueue := func(pl, ti int) {
		mu.Lock()
		queue = append(queue, queuedTrack{playlist: pl, track: ti})
		qc := len(queue)
		mu.Unlock()
		queueCount.Set(qc)
	}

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
						swiftui.Button("Play", func() { selectTrack(pi, 0) }).ButtonStyle(swiftui.ButtonStyleBorderedProminent),
						swiftui.Button("Queue All", func() {
							for ti := range pl.tracks {
								addToQueue(pi, ti)
							}
						}).ButtonStyle(swiftui.ButtonStyleBordered),
					).Spacing(8),
				).Spacing(8).Padding(10),
			).FillWidth(),
		)
	}

	visualizer := func() swiftui.View {
		var bars []swiftui.Viewable
		for i := range vizBars {
			i := i
			bars = append(bars, swiftui.DynamicView(vizTick, func(_ int) swiftui.View {
				h := max(vizBars[i].Get()*80, 4)
				return swiftui.RoundedRectangle(3).
					ForegroundStyle(swiftui.ColorRGBA(0.3, 0.7, 1.0, 0.8)).
					FrameSize(16, h)
			}))
		}
		return swiftui.HStack(bars...).Spacing(4).Frame(swiftui.FrameOptions{Height: 80, Alignment: swiftui.AlignBottom})
	}

	sheetContent := swiftui.DynamicView(trackState, func(_ int) swiftui.View {
		t, ok := currentTrackInfo()
		if !ok {
			return swiftui.Text("No track selected")
		}
		return swiftui.VStack(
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
			swiftui.Slider("", positionState.Binding(), 0, float64(t.duration)),
			swiftui.HStack(
				swiftui.DynamicView(positionState, func(pos float64) swiftui.View {
					return swiftui.Text(formatDuration(int(pos))).Font(swiftui.FontCaption).ForegroundStyleNamed("secondary")
				}),
				swiftui.Spacer(),
				swiftui.Text(formatDuration(t.duration)).Font(swiftui.FontCaption).ForegroundStyleNamed("secondary"),
			),
			swiftui.HStack(
				swiftui.ButtonView(swiftui.ImageSystem("shuffle").ForegroundStyleNamed("secondary"), func() {}),
				swiftui.ButtonView(swiftui.ImageSystem("backward.fill").ImageScale(swiftui.ImageScaleLarge), prevTrack),
				swiftui.DynamicView(playingState, func(playing bool) swiftui.View {
					icon := "play.fill"
					if playing {
						icon = "pause.fill"
					}
					return swiftui.ButtonView(swiftui.ImageSystem(icon).ImageScale(swiftui.ImageScaleLarge).Font(swiftui.FontTitle), togglePlay)
				}),
				swiftui.ButtonView(swiftui.ImageSystem("forward.fill").ImageScale(swiftui.ImageScaleLarge), nextTrack),
				swiftui.ButtonView(swiftui.ImageSystem("repeat").ForegroundStyleNamed("secondary"), func() {}),
			).Spacing(24),
			swiftui.HStack(
				swiftui.ImageSystem("speaker.fill").ForegroundStyleNamed("secondary").ImageScale(swiftui.ImageScaleSmall),
				swiftui.Slider("", volumeState.Binding(), 0, 100),
				swiftui.ImageSystem("speaker.wave.3.fill").ForegroundStyleNamed("secondary").ImageScale(swiftui.ImageScaleSmall),
			).Spacing(8),
			swiftui.Spacer(),
		).Spacing(12).Padding(24).BackgroundStyle(swiftui.BackgroundUltraThinMaterial)
	})

	queuePopover := swiftui.DynamicView(queueCount, func(_ int) swiftui.View {
		mu.Lock()
		q := make([]queuedTrack, len(queue))
		copy(q, queue)
		mu.Unlock()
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
			swiftui.DynamicView(trackState, func(_ int) swiftui.View {
				t, ok := currentTrackInfo()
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
								playingState.Set(true)
								sheetState.Set(true)
							}).ButtonStyle(swiftui.ButtonStyleBorderedProminent),
							swiftui.Button("Open Queue", func() {
								queuePopoverState.Set(true)
							}).ButtonStyle(swiftui.ButtonStyleBordered),
						).Spacing(8),
					).Spacing(8).FillWidth(),
				).Spacing(16).Padding(14).BackgroundStyle(swiftui.BackgroundRegularMaterial).CornerRadius(16)
			}),
			swiftui.HStack(
				musicStatCard("Playlists", fmt.Sprintf("%d", len(playlists)), "Collections"),
				swiftui.DynamicView(queueCount, func(q int) swiftui.View {
					return musicStatCard("Queue", fmt.Sprintf("%d", q), "Up next")
				}),
				swiftui.DynamicView(volumeState, func(v float64) swiftui.View {
					return musicStatCard("Volume", fmt.Sprintf("%.0f%%", v), "Output")
				}),
			).Spacing(12),
			swiftui.HStack(
				swiftui.GroupBox("Up Next",
					swiftui.DynamicView(queueCount, func(_ int) swiftui.View {
						mu.Lock()
						q := make([]queuedTrack, len(queue))
						copy(q, queue)
						mu.Unlock()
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
					swiftui.DynamicView(playingState, func(playing bool) swiftui.View {
						return swiftui.VStack(
							infoLine("State", playbackStateLabel(playing)),
							infoLine("Current", currentTrackLabel()),
							infoLine("Visualizer", "8 animated bars"),
							infoLine("Sheet", "Detailed now-playing surface"),
						).Spacing(10).Padding(10)
					}),
				).FillWidth(),
			).Spacing(12),
			swiftui.HStack(playlistCards...).Spacing(12),
		).Spacing(16).Padding(20),
	)

	nowPlayingBar := swiftui.DynamicView(trackState, func(_ int) swiftui.View {
		t, ok := currentTrackInfo()
		if !ok {
			return swiftui.Empty()
		}
		return swiftui.VStack(
			swiftui.Divider(),
			swiftui.HStack(
				swiftui.ButtonView(swiftui.ImageSystem("music.note").ForegroundStyle(swiftui.ColorRGBA(0.3, 0.7, 1.0, 1.0)), func() {
					sheetState.Set(true)
				}),
				swiftui.VStack(
					swiftui.Text(t.title).Font(swiftui.FontCaption).FontWeight(swiftui.WeightSemibold),
					swiftui.Text(t.artist).Font(swiftui.FontCaption2).ForegroundStyleNamed("secondary"),
				),
				swiftui.Spacer(),
				swiftui.DynamicView(playingState, func(playing bool) swiftui.View {
					icon := "play.fill"
					if playing {
						icon = "pause.fill"
					}
					return swiftui.ButtonView(swiftui.ImageSystem(icon), togglePlay)
				}),
				swiftui.ButtonView(swiftui.ImageSystem("list.bullet"), func() {
					queuePopoverState.Update(func(v bool) bool { return !v })
				}).Popover(queuePopoverState.Binding(), queuePopover),
			).Padding(8),
			swiftui.DynamicView(positionState, func(pos float64) swiftui.View {
				dur := float64(max(t.duration, 1))
				return swiftui.ProgressViewValue(min(pos, dur), dur).Tint(swiftui.ColorRGBA(0.3, 0.7, 1.0, 1.0))
			}),
		).View
	})

	swiftui.Main(func() {
		if err := swiftui.Run(swiftui.App{StandardMenus: true, Windows: []swiftui.WindowConfig{{
			Title:  "Music Player",
			Width:  600,
			Height: 760,
			Root: swiftui.VStack(
				browseContent,
				nowPlayingBar,
			).Sheet(sheetState.Binding(), sheetContent),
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

func currentTrackLabel() string {
	t, ok := currentTrackInfo()
	if !ok {
		return "None"
	}
	return t.title
}

func infoLine(label, value string) swiftui.View {
	return swiftui.HStack(
		swiftui.Text(label).ForegroundStyleNamed("secondary"),
		swiftui.Spacer(),
		swiftui.Text(value).Font(swiftui.FontCaption).FontWeight(swiftui.WeightMedium),
	).AccessibilityLabel(label).
		AccessibilityValue(value)
}
