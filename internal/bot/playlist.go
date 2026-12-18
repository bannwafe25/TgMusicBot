/*
 * TgMusicBot - Telegram Music Bot
 *  Copyright (c) 2025-2026 Ashok Shau
 *
 *  Licensed under GNU GPL v3
 *  See https://github.com/AshokShau/TgMusicBot
 */

package bot

import (
	"ashokshau/tgmusic/internal/db"
	"ashokshau/tgmusic/internal/downloader"
	"fmt"
	"html"
	"strconv"
	"strings"

	td "github.com/AshokShau/gotdbot"
)

func createPlaylistHandler(c *td.Client, m *td.Message) error {
	deleteCmd(c, m)

	userID := m.SenderID()

	args := Args(m)
	if args == "" {
		_, err := m.ReplyText(c, "<b>Caranya:</b> /createplaylist [nama playlist]", replyOpts)
		return err
	}

	userPlaylists, err := db.Instance.GetUserPlaylists(userID)
	if err != nil {
		c.Logger.Errorf("load playlists before creation: %v", err)
		_, err = m.ReplyText(c, "Gagal load playlist lu. Coba lagi nanti ya.", nil)
		if err != nil {
			c.Logger.Warnf("send playlist load failure in chat %d: %v", m.ChatId, err)
		}
		return err
	}

	if len(userPlaylists) >= 10 {
		_, _ = m.ReplyText(c, "Lu udah nyampe batas maksimal 10 playlist.", nil)
		return td.EndGroups
	}

	if len([]rune(args)) > 40 {
		args = string([]rune(args)[:40])
	}

	playlistID, err := db.Instance.CreatePlaylist(args, userID)
	if err != nil {
		c.Logger.Errorf("create playlist: %v", err)
		_, err = m.ReplyText(c, "Gagal bikin playlist. Coba lagi ya.", nil)
		if err != nil {
			c.Logger.Warnf("send playlist creation failure in chat %d: %v", m.ChatId, err)
		}
		return err
	}

	_, err = m.ReplyText(
		c,
		fmt.Sprintf(
			"Playlist <b>%s</b> berhasil dibikin.\nID: <code>%s</code>",
			args,
			playlistID,
		),
		replyOpts,
	)

	return td.EndGroups
}

func deletePlaylistHandler(c *td.Client, m *td.Message) error {
	deleteCmd(c, m)

	userID := m.SenderID()

	args := Args(m)
	if args == "" {
		_, err := m.ReplyText(
			c,
			"<b>Caranya:</b> /deleteplaylist [id playlist]",
			&td.SendMessageOpts{ParseMode: "HTML"},
		)
		return err
	}

	playlist, err := db.Instance.GetPlaylist(args)
	if err != nil {
		_, err := m.ReplyText(
			c,
			"Playlist yang dimaksud gak ketemu. Cek lagi id playlist-nya ya.",
			nil,
		)
		return err
	}

	if playlist.UserID != userID {
		_, err := m.ReplyText(
			c,
			"Lu cuma bisa hapus playlist yang lu bikin sendiri.",
			nil,
		)
		return err
	}

	err = db.Instance.DeletePlaylist(args, userID)
	if err != nil {
		c.Logger.Errorf("delete playlist: %v", err)
		_, err := m.ReplyText(
			c,
			"Gagal hapus playlist. Coba lagi ya.",
			nil,
		)
		if err != nil {
			c.Logger.Warnf("send playlist deletion failure in chat %d: %v", m.ChatId, err)
		}
		return err
	}

	_, err = m.ReplyText(
		c,
		fmt.Sprintf("Playlist <b>%s</b> berhasil dihapus.", playlist.Name),
		&td.SendMessageOpts{ParseMode: "HTML"},
	)

	return err
}
func addToPlaylistHandler(c *td.Client, m *td.Message) error {
	deleteCmd(c, m)

	userID := m.SenderID()

	args := strings.SplitN(Args(m), " ", 2)
	if len(args) != 2 {
		_, err := m.ReplyText(
			c,
			"<b>Caranya:</b> /addtoplaylist [id playlist] [url lagu]",
			&td.SendMessageOpts{ParseMode: "HTML"},
		)
		return err
	}

	playlistID := args[0]
	songURL := args[1]

	playlist, err := db.Instance.GetPlaylist(playlistID)
	if err != nil {
		_, err := m.ReplyText(
			c,
			"Playlist yang dimaksud gak ketemu. Cek lagi id playlist-nya ya.",
			nil,
		)
		return err
	}

	if playlist.UserID != userID {
		_, err := m.ReplyText(
			c,
			"Lu cuma bisa ubah playlist yang lu bikin sendiri.",
			nil,
		)
		return err
	}

	wrapper := downloader.NewDlWrapper(songURL)
	if !wrapper.IsValid() {
		_, err := m.ReplyText(
			c,
			"URL-nya gak valid atau platform-nya gak didukung.",
			nil,
		)
		return err
	}

	trackInfo, err := wrapper.GetInfo()
	if err != nil {
		c.Logger.Warnf("load playlist track info in chat %d: %v", m.ChatId, err)
		_, err := m.ReplyText(
			c,
			"Gagal ambil info lagu. Coba lagi ya.",
			nil,
		)
		if err != nil {
			c.Logger.Warnf("send playlist track failure in chat %d: %v", m.ChatId, err)
		}
		return err
	}

	if trackInfo.Results == nil || len(trackInfo.Results) == 0 {
		_, err := m.ReplyText(
			c,
			"Gak ada lagu yang bisa diputar dari link itu.",
			nil,
		)
		return err
	}

	song := db.Song{
		URL:      trackInfo.Results[0].Url,
		Name:     trackInfo.Results[0].Title,
		TrackID:  trackInfo.Results[0].Id,
		Duration: trackInfo.Results[0].Duration,
		Platform: trackInfo.Results[0].Platform,
	}

	err = db.Instance.AddSongToPlaylist(playlistID, song)
	if err != nil {
		c.Logger.Errorf("add track to playlist: %v", err)
		_, err := m.ReplyText(
			c,
			"Gagal nambahin lagu ke playlist. Coba lagi ya.",
			nil,
		)
		if err != nil {
			c.Logger.Warnf("send playlist add failure in chat %d: %v", m.ChatId, err)
		}
		return err
	}

	_, err = m.ReplyText(
		c,
		fmt.Sprintf(
			"Lagu <b>%s</b> udah ditambahin ke playlist <b>%s</b>.",
			song.Name,
			playlist.Name,
		),
		replyOpts,
	)

	return err
}

func removeFromPlaylistHandler(c *td.Client, m *td.Message) error {
	deleteCmd(c, m)

	userID := m.SenderID()

	args := strings.SplitN(Args(m), " ", 2)
	if len(args) != 2 {
		_, err := m.ReplyText(
			c,
			"<b>Caranya:</b> /removefromplaylist [id playlist] [nomor atau url lagu]",
			&td.SendMessageOpts{ParseMode: "HTML"},
		)
		return err
	}

	playlistID := args[0]
	songIdentifier := args[1]

	playlist, err := db.Instance.GetPlaylist(playlistID)
	if err != nil {
		_, err = m.ReplyText(c, "Playlist gak ketemu.", nil)
		return err
	}

	if playlist.UserID != userID {
		_, err = m.ReplyText(c, "Playlist ini bukan punya lu.", nil)
		return err
	}

	songIndex, err := strconv.Atoi(songIdentifier)
	var trackID string

	if err == nil {
		if songIndex < 1 || songIndex > len(playlist.Songs) {
			_, err := m.ReplyText(c, "Nomor lagu gak valid.", nil)
			return err
		}
		trackID = playlist.Songs[songIndex-1].TrackID
	} else {
		for _, song := range playlist.Songs {
			if song.URL == songIdentifier || song.TrackID == songIdentifier {
				trackID = song.TrackID
				break
			}
		}
	}

	if trackID == "" {
		_, err = m.ReplyText(c, "Lagunya gak ketemu di playlist.", nil)
		return err
	}

	err = db.Instance.RemoveSongFromPlaylist(playlistID, trackID)
	if err != nil {
		c.Logger.Errorf("remove song from playlist: %v", err)
		_, err = m.ReplyText(c, "Gagal hapus lagu. Coba lagi ya.", nil)
		if err != nil {
			c.Logger.Warnf("send playlist removal failure in chat %d: %v", m.ChatId, err)
		}
		return err
	}

	_, err = m.ReplyText(c, fmt.Sprintf("Lagu dihapus dari playlist '%s'.", playlist.Name), nil)
	return err
}

func playlistInfoHandler(c *td.Client, m *td.Message) error {
	deleteCmd(c, m)

	args := Args(m)
	if args == "" {
		_, err := m.ReplyText(
			c,
			"<b>Caranya:</b> /playlistinfo [id playlist]",
			&td.SendMessageOpts{ParseMode: "HTML"},
		)
		return err
	}

	playlist, err := db.Instance.GetPlaylist(args)
	if err != nil {
		_, err = m.ReplyText(c, "Playlist gak ketemu.", nil)
		return err
	}

	ownerName := "Unknown"
	if owner, err := c.GetUser(playlist.UserID); err == nil && owner != nil {
		ownerName = owner.FirstName
	}

	var songs []string
	for i, song := range playlist.Songs {
		songs = append(songs, fmt.Sprintf("%d. %s (%s)", i+1, song.Name, song.URL))
	}

	text := fmt.Sprintf(
		"<b>Info Playlist</b>\n\n<b>Nama:</b> %s\n<b>Owner:</b> %s\n<b>Lagu:</b> %d\n\n%s",
		playlist.Name,
		ownerName,
		len(playlist.Songs),
		strings.Join(songs, "\n"),
	)

	if len([]rune(text)) > 3000 {
		var sb strings.Builder
		sb.WriteString("<h5>🎵 Info Playlist</h5>")
		sb.WriteString(fmt.Sprintf("<p><b>Nama:</b> %s<br><b>Owner:</b> %s<br><b>Lagu:</b> %d</p>", html.EscapeString(playlist.Name), html.EscapeString(ownerName), len(playlist.Songs)))
		sb.WriteString("<details>")
		sb.WriteString("<summary><b>📜 Klik buat Liat Daftar Lagu</b></summary>")
		sb.WriteString("<br>")
		sb.WriteString("<table bordered striped>")
		sb.WriteString("<tr>")
		sb.WriteString("<th align='center'><b>#</b></th>")
		sb.WriteString("<th align='left'><b>Judul Lagu</b></th>")
		sb.WriteString("</tr>")

		for i, song := range playlist.Songs {
			trackName := html.EscapeString(song.Name)
			trackURL := html.EscapeString(song.URL)
			var trackLink string
			if trackURL != "" {
				trackLink = fmt.Sprintf("<a href='%s'>%s</a>", trackURL, trackName)
			} else {
				trackLink = trackName
			}

			sb.WriteString("<tr>")
			sb.WriteString(fmt.Sprintf("<td align='center'>%d</td>", i+1))
			sb.WriteString(fmt.Sprintf("<td align='left'>%s</td>", trackLink))
			sb.WriteString("</tr>")
		}
		sb.WriteString("</table>")
		sb.WriteString("</details>")

		richMessage := &td.InputRichMessage{Source: &td.RichMessageSourceHtml{Text: sb.String()}}
		_, err = m.ReplyRichMessage(c, richMessage, nil)
		return err
	}

	_, err = m.ReplyText(c, text, &td.SendMessageOpts{ParseMode: "HTML"})
	return err
}

func myPlaylistsHandler(c *td.Client, m *td.Message) error {
	deleteCmd(c, m)

	userID := m.SenderID()

	playlists, err := db.Instance.GetUserPlaylists(userID)
	if err != nil {
		c.Logger.Errorf("load playlists: %v", err)
		_, err := m.ReplyText(c, "Gagal load playlist. Coba lagi ya.", nil)
		if err != nil {
			c.Logger.Warnf("send playlist load failure in chat %d: %v", m.ChatId, err)
		}
		return err
	}

	if len(playlists) == 0 {
		_, err := m.ReplyText(c, "Lu belum punya playlist.", nil)
		return err
	}

	var playlistInfo []string
	for _, playlist := range playlists {
		playlistInfo = append(
			playlistInfo,
			fmt.Sprintf("- %s (<code>%s</code>)", playlist.Name, playlist.ID),
		)
	}

	_, err = m.ReplyText(
		c,
		fmt.Sprintf("<b>Playlist Gue</b>\n\n%s", strings.Join(playlistInfo, "\n")),
		&td.SendMessageOpts{ParseMode: "HTML"},
	)

	return err
}
