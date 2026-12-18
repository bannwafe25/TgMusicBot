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
	"fmt"
	"strconv"

	td "github.com/AshokShau/gotdbot"
)

func loopHandler(c *td.Client, m *td.Message) error {
	if !adminMode(c, m) {
		return td.EndGroups
	}

	chatID := m.ChatId

	if !cache.ChatCache.IsActive(chatID) {
		_, err := m.ReplyText(c, "Gak ada musik yang lagi diputar di video chat.", nil)
		return err
	}

	args := Args(m)
	if args == "" {
		_, err := m.ReplyText(c, "<b>Kontrol Loop</b>\n\n<b>Caranya:</b> <code>/loop [jumlah]</code>\n0 buat matiin loop\n1-10 buat set jumlah pengulangan", &td.SendMessageOpts{ParseMode: "HTML"})
		return err
	}

	argsInt, err := strconv.Atoi(args)
	if err != nil {
		_, _ = m.ReplyText(c, "Nilai loop gak valid. Masukin angka antara 0 sampai 10.", nil)
		return nil
	}

	if argsInt < 0 || argsInt > 10 {
		_, err = m.ReplyText(c, "Jumlah loop harus antara 0 sampai 10.", nil)
		return err
	}

	cache.ChatCache.SetLoopCount(chatID, argsInt)

	var action string
	if argsInt == 0 {
		action = "Looping has been disabled"
	} else {
		action = fmt.Sprintf("Loop diset %d kali", argsInt)
	}

	_, err = m.ReplyText(c, fmt.Sprintf("%s.\nDiubah oleh: %s", action, firstName(c, m)), nil)
	if err != nil {
		c.Logger.Warnf("send loop update in chat %d: %v", chatID, err)
	}
	return err
}
