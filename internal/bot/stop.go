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
	"fmt"

	td "github.com/AshokShau/gotdbot"
)

func stopHandler(c *td.Client, m *td.Message) error {
	if !adminMode(c, m) {
		return td.EndGroups
	}

	chatID := m.ChatId
	if !cache.ChatCache.IsActive(chatID) {
		_, _ = m.ReplyText(c, "Bot lagi gak streaming di video chat.", nil)
		return nil
	}

	_ = calls.Calls.Stop(chatID, false)
	_, err := m.ReplyText(c, fmt.Sprintf("<b>Stream dihentikan oleh</b> %s", firstName(c, m)), replyOpts)
	if err != nil {
		c.Logger.Warnf("send stop confirmation in chat %d: %v", chatID, err)
	}
	return err
}
