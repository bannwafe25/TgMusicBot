/*
 * TgMusicBot - Telegram Music Bot
 *  Copyright (c) 2025-2026 Ashok Shau
 *
 *  Licensed under GNU GPL v3
 *  See https://github.com/AshokShau/TgMusicBot
 */

package bot

import (
	"ashokshau/tgmusic/internal/cache"
	"ashokshau/tgmusic/internal/calls"
	"ashokshau/tgmusic/internal/db"
	"ashokshau/tgmusic/internal/utils"
	"fmt"
	"html"
	"log"
	"strings"

	td "github.com/AshokShau/gotdbot"
)

func playCallbackHandler(c *td.Client, cb *td.UpdateNewCallbackQuery) error {
	data := cb.DataString()
	if !adminModeCB(c, cb) {
		return td.EndGroups
	}

	chatID := cb.ChatId
	user, err := c.GetUser(cb.SenderUserId)
	if err != nil {
		c.Logger.Warnf("get playback callback user %d in chat %d: %v", cb.SenderUserId, chatID, err)
		user = &td.User{FirstName: "Unknown", Id: cb.SenderUserId}
	}

	if !cache.ChatCache.IsActive(chatID) {
		text := "Gak ada musik yang lagi diputar."
		_ = cb.Answer(c, text, nil)
		if _, editErr := cb.EditMessageText(c, text, &td.EditMessageTextOpts{ReplyMarkup: utils.ControlButtons(""), ParseMode: "HTML", DisableWebPagePreview: true}); editErr != nil && !strings.Contains(editErr.Error(), "MESSAGE_NOT_MODIFIED") {
			return fmt.Errorf("edit playback callback message in chat %d: %w", chatID, editErr)
		}
		return nil
	}

	currentTrack := cache.ChatCache.GetPlayingTrack(chatID)
	if currentTrack == nil {
		_ = cb.Answer(c, "Gak ada musik yang lagi diputar.", nil)
		if _, editErr := cb.EditMessageText(c, "Gak ada musik yang lagi diputar.", &td.EditMessageTextOpts{ReplyMarkup: utils.ControlButtons(""), ParseMode: "HTML", DisableWebPagePreview: true}); editErr != nil && !strings.Contains(editErr.Error(), "MESSAGE_NOT_MODIFIED") {
			return fmt.Errorf("edit playback callback message in chat %d: %w", chatID, editErr)
		}
		return nil
	}

	buildTrackMessage := func(status, emoji string) string {
		escURL := html.EscapeString(currentTrack.URL)
		escName := html.EscapeString(currentTrack.Name)
		escUser := html.EscapeString(currentTrack.User)
		return fmt.Sprintf("<h3>%s %s</h3>"+
			"<table bordered>"+
			"<tr><th>Lagu</th><td><a href='%s'>%s</a></td></tr>"+
			"<tr><th>Durasi</th><td>%s</td></tr>"+
			"<tr><th>Diminta oleh</th><td>%s</td></tr>"+
			"</table>",
			emoji, status,
			escURL, escName,
			utils.SecToMin(currentTrack.Duration),
			escUser,
		)
	}

	switch {
	case strings.Contains(data, "play_skip"):
		_ = calls.Calls.PlayNext(c, chatID)
		_ = cb.Answer(c, "Lagu dilewati.", nil)
		if deleteErr := c.DeleteMessages(chatID, []int64{cb.MessageId}, &td.DeleteMessagesOpts{Revoke: true}); deleteErr != nil {
			c.Logger.Warnf("delete playback callback message in chat %d: %v", chatID, deleteErr)
		}
		return nil

	case strings.Contains(data, "play_stop"):
		_ = calls.Calls.Stop(chatID, false)
		msg := fmt.Sprintf("<b>Pemutar dihentikan.</b>\nDiminta oleh: %s", html.EscapeString(user.FirstName))
		_ = cb.Answer(c, "Pemutar dihentikan.", nil)
		_, editErr := cb.EditMessageText(c, msg, &td.EditMessageTextOpts{ReplyMarkup: utils.ControlButtons(""), ParseMode: "HTML", DisableWebPagePreview: true})
		if editErr != nil && !strings.Contains(editErr.Error(), "MESSAGE_NOT_MODIFIED") {
			return fmt.Errorf("edit stopped playback message in chat %d: %w", chatID, editErr)
		}
		return nil

	case strings.Contains(data, "play_pause"):
		if _, err = calls.Calls.Pause(chatID); err != nil {
			c.Logger.Warnf("pause playback via callback in chat %d: %v", chatID, err)
			_ = cb.Answer(c, "Gagal jeda pemutar.", nil)
			if _, editErr := cb.EditMessageText(c, "Gagal jeda pemutar.", &td.EditMessageTextOpts{ReplyMarkup: utils.ControlButtons(""), ParseMode: "HTML", DisableWebPagePreview: true}); editErr != nil && !strings.Contains(editErr.Error(), "MESSAGE_NOT_MODIFIED") {
				return fmt.Errorf("edit playback callback failure in chat %d: %w", chatID, editErr)
			}
			return nil
		}
		_ = cb.Answer(c, "Pemutar dijeda.", nil)
		text := buildTrackMessage("Dijeda", "⏸") + fmt.Sprintf("\n\nDijeda oleh %s", html.EscapeString(user.FirstName))
		if _, richErr := cb.EditRichMessageHTML(c, text, &td.EditRichTextOpts{ReplyMarkup: utils.ControlButtons("pause")}); richErr != nil && !strings.Contains(richErr.Error(), "MESSAGE_NOT_MODIFIED") {
			log.Printf("rich callback card failed in chat %d: %v", cb.ChatId, richErr)
			if _, editErr := cb.EditMessageText(c, text, &td.EditMessageTextOpts{ReplyMarkup: utils.ControlButtons("pause"), ParseMode: "HTML", DisableWebPagePreview: true}); editErr != nil && !strings.Contains(editErr.Error(), "MESSAGE_NOT_MODIFIED") {
				return fmt.Errorf("edit playback callback in chat %d: %w", chatID, editErr)
			}
		}
		return nil

	case strings.Contains(data, "play_resume"):
		if _, err := calls.Calls.Resume(chatID); err != nil {
			c.Logger.Warnf("resume playback via callback in chat %d: %v", chatID, err)
			_ = cb.Answer(c, "Gagal lanjut pemutar.", nil)
			if _, editErr := cb.EditMessageText(c, "Gagal lanjut pemutar.", &td.EditMessageTextOpts{ReplyMarkup: utils.ControlButtons("pause"), ParseMode: "HTML", DisableWebPagePreview: true}); editErr != nil && !strings.Contains(editErr.Error(), "MESSAGE_NOT_MODIFIED") {
				return fmt.Errorf("edit playback callback failure in chat %d: %w", chatID, editErr)
			}
			return nil
		}
		_ = cb.Answer(c, "Pemutar dilanjutkan.", nil)
		text := buildTrackMessage("Sedang Diputar", "▶") + fmt.Sprintf("\n\nDilanjutkan oleh %s", html.EscapeString(user.FirstName))
		if _, richErr := cb.EditRichMessageHTML(c, text, &td.EditRichTextOpts{ReplyMarkup: utils.ControlButtons("resume")}); richErr != nil && !strings.Contains(richErr.Error(), "MESSAGE_NOT_MODIFIED") {
			log.Printf("rich callback card failed in chat %d: %v", cb.ChatId, richErr)
			if _, editErr := cb.EditMessageText(c, text, &td.EditMessageTextOpts{ReplyMarkup: utils.ControlButtons("resume"), ParseMode: "HTML", DisableWebPagePreview: true}); editErr != nil && !strings.Contains(editErr.Error(), "MESSAGE_NOT_MODIFIED") {
				return fmt.Errorf("edit playback callback in chat %d: %w", chatID, editErr)
			}
		}
		return nil

	case strings.Contains(data, "play_mute"):
		if _, err := calls.Calls.Mute(chatID); err != nil {
			c.Logger.Warnf("mute playback via callback in chat %d: %v", chatID, err)
			_ = cb.Answer(c, "Gagal bisukan pemutar.", nil)
			if _, editErr := cb.EditMessageText(c, "Gagal bisukan pemutar.", &td.EditMessageTextOpts{ReplyMarkup: utils.ControlButtons("mute"), ParseMode: "HTML", DisableWebPagePreview: true}); editErr != nil && !strings.Contains(editErr.Error(), "MESSAGE_NOT_MODIFIED") {
				return fmt.Errorf("edit playback callback failure in chat %d: %w", chatID, editErr)
			}
			return nil
		}
		_ = cb.Answer(c, "Pemutar dibisukan.", nil)
		text := buildTrackMessage("Dibisukan", "🔇") + fmt.Sprintf("\n\nDibisukan oleh %s", html.EscapeString(user.FirstName))
		if _, richErr := cb.EditRichMessageHTML(c, text, &td.EditRichTextOpts{ReplyMarkup: utils.ControlButtons("mute")}); richErr != nil && !strings.Contains(richErr.Error(), "MESSAGE_NOT_MODIFIED") {
			log.Printf("rich callback card failed in chat %d: %v", cb.ChatId, richErr)
			if _, editErr := cb.EditMessageText(c, text, &td.EditMessageTextOpts{ReplyMarkup: utils.ControlButtons("mute"), ParseMode: "HTML", DisableWebPagePreview: true}); editErr != nil && !strings.Contains(editErr.Error(), "MESSAGE_NOT_MODIFIED") {
				return fmt.Errorf("edit playback callback in chat %d: %w", chatID, editErr)
			}
		}
		return nil

	case strings.Contains(data, "play_unmute"):
		if _, err := calls.Calls.Unmute(chatID); err != nil {
			c.Logger.Warnf("unmute playback via callback in chat %d: %v", chatID, err)
			_ = cb.Answer(c, "Gagal bunyikan pemutar.", nil)
			if _, editErr := cb.EditMessageText(c, "Gagal bunyikan pemutar.", &td.EditMessageTextOpts{ReplyMarkup: utils.ControlButtons("unmute"), ParseMode: "HTML"}); editErr != nil && !strings.Contains(editErr.Error(), "MESSAGE_NOT_MODIFIED") {
				return fmt.Errorf("edit playback callback failure in chat %d: %w", chatID, editErr)
			}
			return nil
		}
		_ = cb.Answer(c, "Pemutar dibunyikan.", nil)
		text := buildTrackMessage("Sedang Diputar", "▶") + fmt.Sprintf("\n\nDibunyikan oleh %s", html.EscapeString(user.FirstName))
		if _, richErr := cb.EditRichMessageHTML(c, text, &td.EditRichTextOpts{ReplyMarkup: utils.ControlButtons("unmute")}); richErr != nil && !strings.Contains(richErr.Error(), "MESSAGE_NOT_MODIFIED") {
			log.Printf("rich callback card failed in chat %d: %v", cb.ChatId, richErr)
			if _, editErr := cb.EditMessageText(c, text, &td.EditMessageTextOpts{ReplyMarkup: utils.ControlButtons("unmute"), ParseMode: "HTML", DisableWebPagePreview: true}); editErr != nil && !strings.Contains(editErr.Error(), "MESSAGE_NOT_MODIFIED") {
				return fmt.Errorf("edit playback callback in chat %d: %w", chatID, editErr)
			}
		}
		return nil

	case strings.Contains(data, "play_add_to_list"):
		playlists, err := db.Instance.GetUserPlaylists(cb.SenderUserId)
		if err != nil {
			c.Logger.Errorf("get playlists for callback user %d: %v", cb.SenderUserId, err)
			_ = cb.Answer(c, "Gagal load playlist.", nil)
			return nil
		}

		var playlistID string
		if len(playlists) == 0 {
			playlistID, err = db.Instance.CreatePlaylist("My Playlist (TgMusic)", cb.SenderUserId)
			if err != nil {
				c.Logger.Errorf("create callback playlist for user %d: %v", cb.SenderUserId, err)
				_ = cb.Answer(c, "Gagal bikin playlist.", nil)
				return nil
			}
		} else {
			playlistID = playlists[0].ID
		}

		song := db.Song{
			URL:      currentTrack.URL,
			Name:     currentTrack.Name,
			TrackID:  currentTrack.TrackID,
			Duration: currentTrack.Duration,
			Platform: currentTrack.Platform,
		}

		err = db.Instance.AddSongToPlaylist(playlistID, song)
		if err != nil {
			c.Logger.Errorf("add track to callback playlist %s: %v", playlistID, err)
			_ = cb.Answer(c, "Gagal nambahin lagu ke playlist.", nil)
			return nil
		}

		playlist, err := db.Instance.GetPlaylist(playlistID)
		if err != nil {
			c.Logger.Errorf("load callback playlist %s: %v", playlistID, err)
			_ = cb.Answer(c, "Playlist gak ketemu.", nil)
			return nil
		}

		_ = cb.Answer(c, fmt.Sprintf("Lagu \"%s\" ditambahin ke playlist \"%s\".", song.Name, playlist.Name), nil)
		return nil

	case strings.HasPrefix(data, "play_now_"):
		trackID := strings.TrimPrefix(data, "play_now_")
		if strings.HasPrefix(data, "play_now_hash_") {
			trackID = ""
			for _, track := range cache.ChatCache.GetQueue(chatID) {
				if track != nil && utils.PlayNowCallbackData(track.TrackID) == data {
					trackID = track.TrackID
					break
				}
			}
		}
		if ok := cache.ChatCache.MoveTrackToFront(chatID, trackID); !ok {
			_ = cb.Answer(c, "Lagu gak ketemu di antrean.", nil)
			return nil
		}

		_ = cb.Answer(c, "Sekarang diputar.", nil)
		_ = calls.Calls.PlayNext(c, chatID)

		if deleteErr := c.DeleteMessages(chatID, []int64{cb.MessageId}, &td.DeleteMessagesOpts{Revoke: true}); deleteErr != nil {
			c.Logger.Warnf("delete playback callback message in chat %d: %v", chatID, deleteErr)
		}
		return nil
	}

	text := buildTrackMessage("Sedang Diputar", "▶")
	if _, richErr := cb.EditRichMessageHTML(c, text, &td.EditRichTextOpts{ReplyMarkup: utils.ControlButtons("resume")}); richErr != nil {
		log.Printf("rich callback card failed in chat %d: %v", cb.ChatId, richErr)
		_, _ = cb.EditMessageText(c, text, &td.EditMessageTextOpts{ReplyMarkup: utils.ControlButtons("resume"), ParseMode: "HTML", DisableWebPagePreview: true})
	}
	return nil
}

func vcPlayHandler(c *td.Client, cb *td.UpdateNewCallbackQuery) error {
	data := cb.DataString()

	if strings.Contains(data, "vcplay_close") {
		_ = cb.Answer(c, "Tutup panel.", nil)
		if deleteErr := c.DeleteMessages(cb.ChatId, []int64{cb.MessageId}, &td.DeleteMessagesOpts{Revoke: true}); deleteErr != nil {
			c.Logger.Warnf("delete vcplay callback message in chat %d: %v", cb.ChatId, deleteErr)
		}
		return nil
	}

	c.Logger.Info("Received vcplay callback", "data", data)
	return nil
}
