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

	td "github.com/AshokShau/gotdbot"
)

func autoplayHandler(c *td.Client, m *td.Message) error {
	if !adminMode(c, m) {
		return td.EndGroups
	}

	chatID := m.ChatId

	if cache.ChatCache.GetPlayingTrack(chatID) == nil {
		_, err := m.ReplyText(c, "Bot lagi gak streaming di video chat.", nil)
		return err
	}

	state := cache.ChatCache.GetAutoplay(chatID)
	text := "<b>Kontrol Autoplay</b>\n\nKalau autoplay nyala, bot bakal otomatis muterin lagu rekomendasi dari platform yang didukung pas antrean kosong."
	button := autoplayButton(state)

	_, err := m.ReplyText(c, text, &td.SendMessageOpts{
		ParseMode:   "HTML",
		ReplyMarkup: button,
	})
	return err
}

func autoplayCallbackHandler(c *td.Client, cb *td.UpdateNewCallbackQuery) error {
	if !adminModeCB(c, cb) {
		return nil
	}

	chatID := cb.ChatId
	if cache.ChatCache.GetPlayingTrack(chatID) == nil {
		_ = cb.Answer(c, "Bot lagi gak streaming di video chat.", &td.CallbackAnswerOpts{ShowAlert: true})
		return nil
	}

	state := cache.ChatCache.GetAutoplay(chatID)
	newState := !state
	cache.ChatCache.SetAutoplay(chatID, newState)

	text := "<b>Autoplay Control</b>\n\nWhen autoplay is enabled, the bot will automatically play recommended songs from supported platforms when the queue is empty."
	button := autoplayButton(newState)

	_, err := cb.EditMessageText(c, text, &td.EditMessageTextOpts{
		ParseMode:   "HTML",
		ReplyMarkup: button,
	})
	if err != nil {
		return fmt.Errorf("edit autoplay message in chat %d: %w", chatID, err)
	}

	var status string
	if newState {
		status = "aktif"
	} else {
		status = "nonaktif"
	}
	_ = cb.Answer(c, fmt.Sprintf("Autoplay sekarang %s.", status), nil)

	return nil
}

func autoplayButton(state bool) *td.ReplyMarkupInlineKeyboard {
	var text string
	if state {
		text = "Autoplay: ON | ✅"
	} else {
		text = "Autoplay: OFF | ❌"
	}

	return &td.ReplyMarkupInlineKeyboard{
		Rows: [][]td.InlineKeyboardButton{
			{
				{
					Text: text,
					Type: &td.InlineKeyboardButtonTypeCallback{
						Data: []byte("autoplay_toggle"),
					},
				},
			},
		},
	}
}
