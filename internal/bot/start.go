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
	"log"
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
		name := firstName(c, m)
		if name == "" || name == "Unknown" {
			name = "Bro"
		}
		textBody := fmt.Sprintf(
			"<h3>Halo, %s! 👋</h3>\n"+
				"<p><b>%s</b> bisa muterin musik dan video kualitas tinggi langsung di voice chat & video chat Telegram.</p>\n"+
				"<p><b>Platform yang didukung:</b> YouTube, Spotify, Apple Music, SoundCloud, Deezer, Twitch, dan banyak lagi.</p>\n"+
				"<p>Pake tombol di bawah buat nambahin bot ke grup lu atau liat-liat perintah yang tersedia.</p>",
			name,
			c.Me().FirstName,
		)

		richMessage := &td.InputRichMessage{
			Source: &td.RichMessageSourceHtml{
				Text: fmt.Sprintf(
					"<figure><img src=\"tg://photo?id=1\"/></figure>\n%s"+
						"<tg-button-row align=\"stretch\"><tg-button type=\"url\" url=\"https://t.me/%s?startgroup=true\" style=\"primary\">➕ Tambah Gue ke Group Lu</tg-button></tg-button-row>"+
						"<tg-button-row align=\"center\"><tg-button type=\"callback_data\" data=\"help_all\" style=\"default\">🆘 Bantuan</tg-button></tg-button-row>"+
						"<tg-button-row align=\"center\"><tg-button type=\"url\" url=\"%s\" style=\"default\">Update ↗</tg-button>"+
						"<tg-button type=\"url\" url=\"%s\" style=\"default\">Grup ↗</tg-button></tg-button-row>"+
						"<tg-button-row align=\"center\"><tg-button type=\"url\" url=\"https://github.com/AshokShau/TgMusicBot\" style=\"primary\">💻 Kode Sumber ↗</tg-button></tg-button-row>",
					textBody,
					c.Me().Usernames.EditableUsername,
					config.SupportChannel,
					config.SupportGroup,
				),
				Media: []td.InputRichMessageMedia{{
					Id: "1",
					Media: &td.InputMessagePhoto{
						Photo: &td.InputPhoto{Photo: &td.InputFileRemote{Id: config.StartImg}},
					},
				}},
			},
		}

		_, err := m.ReplyRichMessage(c, richMessage, &td.SendMessageOpts{})
		if err != nil {
			log.Printf("rich /start failed in chat %d: %v, falling back to photo", m.ChatId, err)
			_, err = c.SendPhoto(m.ChatId, &td.InputFileRemote{Id: config.StartImg}, &td.SendPhotoOpts{
				Caption:     textBody,
				ParseMode:   "HTML",
				ReplyMarkup: utils.AddMeMarkup(c.Me().Usernames.EditableUsername),
			})
		}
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
