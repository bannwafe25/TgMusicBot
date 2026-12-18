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
	"strconv"

	td "github.com/AshokShau/gotdbot"
)

func seekHandler(c *td.Client, m *td.Message) error {
	if !adminMode(c, m) {
		return td.EndGroups
	}
	chatID := m.ChatId

	if !cache.ChatCache.IsActive(chatID) {
		_, err := m.ReplyText(c, "Bot lagi gak streaming di video chat.", nil)
		return err
	}

	playingSong := cache.ChatCache.GetPlayingTrack(chatID)
	if playingSong == nil {
		_, err := m.ReplyText(c, "Bot lagi gak streaming di video chat.", nil)
		return err
	}

	args := Args(m)
	if args == "" {
		_, _ = m.ReplyText(c, "<b>Caranya:</b> /seek durasi\n<b>Contoh:</b> <code>/seek 15</code>", replyOpts)
		return nil
	}

	seekTime, err := strconv.Atoi(args)
	if err != nil {
		_, _ = m.ReplyText(c, "Waktu seek gak valid. Masukin jumlah detik yang valid ya.", nil)
		return nil
	}

	if seekTime < 10 {
		_, _ = m.ReplyText(c, "Seek minimal 10 detik.", nil)
		return nil
	}

	currDur, err := calls.Calls.PlayedTime(chatID)
	if err != nil {
		c.Logger.Warnf("read playback time in chat %d: %v", chatID, err)
		_, replyErr := m.ReplyText(c, "Gagal baca waktu pemutar. Coba lagi ya.", nil)
		if replyErr != nil {
			c.Logger.Warnf("send playback time failure in chat %d: %v", chatID, replyErr)
		}
		return replyErr
	}

	toSeek := int32(currDur) + int32(seekTime)
	if toSeek >= playingSong.Duration {
		_, _ = m.ReplyText(c, fmt.Sprintf("Lu gak bisa seek lebih dari durasi lagu. Maksimal %s.", utils.SecToMin(playingSong.Duration)), nil)
		return nil
	}

	if err = calls.Calls.SeekStream(c, chatID, seekTime); err != nil {
		c.Logger.Errorf("seek playback in chat %d: %v", chatID, err)
		_, replyErr := m.ReplyText(c, "Gagal seek pemutar. Coba lagi ya.", nil)
		return replyErr
	}

	_, replyErr := m.ReplyText(c, fmt.Sprintf("<b>Stream dilewatin %s dan lanjut dari %s oleh</b> %s", utils.SecToMin(int32(seekTime)), utils.SecToMin(toSeek), firstName(c, m)), replyOpts)
	return replyErr
}
