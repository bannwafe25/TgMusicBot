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
	"ashokshau/tgmusic/internal/utils"
	"fmt"
	"html"
	"log"
	"math"
	"strings"

	td "github.com/AshokShau/gotdbot"
)

func queueHandler(c *td.Client, m *td.Message) error {
	if !adminMode(c, m) {
		return td.EndGroups
	}

	chatID := m.ChatId

	chat, err := c.GetChat(chatID)
	if err != nil {
		_, _ = m.ReplyText(c, "Gagal ambil info chat.", nil)
		return nil
	}

	queue := cache.ChatCache.GetQueue(chatID)
	if len(queue) == 0 {
		_, _ = m.ReplyText(c, "Antreannya kosong.", nil)
		return nil
	}

	if !cache.ChatCache.IsActive(chatID) {
		_, _ = m.ReplyText(c, "Bot lagi gak streaming di video chat.", nil)
		return nil
	}

	current := queue[0]
	playedTime, _ := calls.Calls.PlayedTime(chatID)

	var b strings.Builder
	b.WriteString("<h3>📋 Antrean di ")
	b.WriteString(html.EscapeString(chat.Title))
	b.WriteString("</h3>")
	b.WriteString("<table bordered>")
	b.WriteString("<tr><th colspan='2'>🎧 Sedang Diputar</th></tr>")
	b.WriteString(fmt.Sprintf("<tr><td><b>Judul</b></td><td><code>%s</code></td></tr>", truncate(current.Name, 45)))
	b.WriteString(fmt.Sprintf("<tr><td><b>Oleh</b></td><td>%s</td></tr>", current.User))
	b.WriteString(fmt.Sprintf("<tr><td><b>Durasi</b></td><td>%s min</td></tr>", utils.SecToMin(current.Duration)))
	b.WriteString("<tr><td><b>Loop</b></td><td>")
	if current.Loop > 0 {
		b.WriteString("On</td></tr>")
	} else {
		b.WriteString("Off</td></tr>")
	}
	b.WriteString("<tr><td><b>Progress</b></td><td>")
	if playedTime > 0 && playedTime < math.MaxInt {
		b.WriteString(utils.SecToMin(int32(playedTime)))
	} else {
		b.WriteString("0:00")
	}
	b.WriteString(" min</td></tr>")
	b.WriteString("</table>")

	if len(queue) > 1 {
		b.WriteString(fmt.Sprintf("<p><b>Berikutnya (%d):</b></p>", len(queue)-1))
		b.WriteString("<table striped>")
		for i, song := range queue[1:] {
			if i >= 14 {
				break
			}
			fmt.Fprintf(&b, "<tr><td>%d</td><td><code>%s</code></td><td>%s min</td></tr>",
				i+1, truncate(song.Name, 45), utils.SecToMin(song.Duration))
		}
		b.WriteString("</table>")

		if len(queue) > 15 {
			b.WriteString(fmt.Sprintf("<p>...dan %d lagu lagi</p>", len(queue)-15))
		}
	}

	b.WriteString(fmt.Sprintf("<p><b>Total:</b> %d lagu</p>", len(queue)))

	text := b.String()
	if len(text) > 4096 {
		var sb strings.Builder
		progress := "0:00"
		if playedTime > 0 && playedTime < math.MaxInt {
			progress = utils.SecToMin(int32(int(playedTime)))
		}
		sb.WriteString(fmt.Sprintf(
			"<b>Queue for %s</b>\n\n<b>Now Playing:</b>\n• <code>%s</code>\n• %s/%s min\n\n<b>Total:</b> %d tracks",
			chat.Title,
			truncate(current.Name, 45),
			progress,
			utils.SecToMin(current.Duration),
			len(queue),
		))
		text = sb.String()
	}

	_, err = m.EditRichMessageHTML(c, text, &td.EditRichTextOpts{})
	if err != nil {
		log.Printf("rich queue page failed in chat %d: %v, falling back", chatID, err)
		_, err = m.ReplyText(c, text, replyOpts)
	}
	if err != nil {
		c.Logger.Warnf("send queue in chat %d: %v", chatID, err)
	}
	return err
}
