/*
 * TgMusicBot - Telegram Music Bot
 *  Copyright (c) 2025-2026 Ashok Shau
 *
 *  Licensed under GNU GPL v3
 *  See https://github.com/AshokShau/TgMusicBot
 */

package bot

import (
	"ashokshau/tgmusic/internal/config"
	"ashokshau/tgmusic/internal/utils"
	"fmt"
	"runtime"
	"time"

	td "github.com/AshokShau/gotdbot"
)

func pingHandler(c *td.Client, m *td.Message) error {
	deleteCmd(c, m)

	start := time.Now()

	msg, err := m.ReplyText(c, "Ping… tunggu bentar ya…", nil)
	if err != nil {
		return err
	}

	latency := time.Since(start).Milliseconds()
	uptime := getFormattedDuration(time.Since(startTime))

	response := fmt.Sprintf(
		"<b>📊 Performa Sistem</b>\n\n"+
			"<b>Latensi Bot:</b> <code>%d ms</code>\n"+
			"<b>Waktu Aktif:</b> <code>%s</code>\n"+
			"<b>Go Routines:</b> <code>%d</code>\n",
		latency, uptime, runtime.NumGoroutine(),
	)

	_, err = msg.EditText(c, response, &td.EditMessageTextOpts{ParseMode: "HTML"})
	if err != nil {
		return fmt.Errorf("edit ping response in chat %d: %w", m.ChatId, err)
	}
	return nil
}

func startHandler(c *td.Client, m *td.Message) error {
	deleteCmd(c, m)

	if m.IsPrivate() {
		response := fmt.Sprintf(
			"<img src=\"%s\"/>\n"+
				"<h3>Halo, %s!</h3>\n"+
				"<p><b>%s</b> bisa muterin musik dan video kualitas tinggi langsung di voice chat & video chat Telegram.</p>\n\n"+
				"<p><b>Platform yang didukung:</b> YouTube, Spotify, Apple Music, SoundCloud, Deezer, Twitch, dan banyak lagi.</p>\n\n"+
				"<p>Pake tombol di bawah buat nambahin bot ke grup lu atau liat-liat perintah yang tersedia.</p>",
			config.StartImg,
			firstName(c, m),
			c.Me().FirstName,
		)

		richMessage := &td.InputRichMessage{
			Source: &td.RichMessageSourceHtml{
				Text: response,
			},
		}

		_, err := m.ReplyRichMessage(c, richMessage, &td.SendMessageOpts{
			ReplyMarkup: utils.AddMeMarkup(c.Me().Usernames.EditableUsername),
		})

		return err
	}

	uptime := getFormattedDuration(time.Since(startTime))
	htmlText := fmt.Sprintf(
		"<h3>%s siap dipake!</h3>\n"+
			"<p><b>Uptime:</b> <code>%s</code></p>\n"+
			"<p><i>Bot pemutar musik premium buat grup & channel Telegram. Putar lagu favorit lu dengan lancar.</i></p>\n\n"+
			"<p><tg-button type=\"url\" url=\"%s\">Update</tg-button> <tg-button type=\"url\" url=\"%s\">Grup</tg-button></p>",
		c.Me().FirstName,
		uptime,
		config.SupportChannel,
		config.SupportGroup,
	)

	richMessage := &td.InputRichMessage{
		Source: &td.RichMessageSourceHtml{
			Text: htmlText,
		},
	}

	_, err := m.ReplyRichMessage(c, richMessage, nil)
	return err
}
