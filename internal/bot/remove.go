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
	"sort"
	"strconv"
	"strings"

	td "github.com/AshokShau/gotdbot"
)

func removeHandler(c *td.Client, m *td.Message) error {
	if !adminMode(c, m) {
		return td.EndGroups
	}

	chatID := m.ChatId

	if !cache.ChatCache.IsActive(chatID) {
		_, _ = m.ReplyText(c, "Bot lagi gak streaming di video chat.", nil)
		return nil
	}

	queue := cache.ChatCache.GetQueue(chatID)
	if len(queue) == 0 {
		_, _ = m.ReplyText(c, "Antreannya lagi kosong.", nil)
		return nil
	}

	args := Args(m)
	if args == "" {
		_, _ = m.ReplyText(c, "<b>Caranya:</b> <code>/remove [nomor atau rentang lagu]</code>\n\nContoh:\n- <code>/remove 1</code> (hapus lagu #1)\n- <code>/remove 1-5</code> (hapus lagu 1 sampai 5)\n- <code>/remove 1,3,5</code> (hapus lagu 1, 3, dan 5)", replyOpts)
		return nil
	}

	var tracksToRemove []int
	for part := range strings.SplitSeq(args, ",") {
		part = strings.TrimSpace(part)
		if strings.Contains(part, "-") {
			rangeParts := strings.Split(part, "-")
			if len(rangeParts) != 2 {
				continue
			}
			start, err1 := strconv.Atoi(strings.TrimSpace(rangeParts[0]))
			end, err2 := strconv.Atoi(strings.TrimSpace(rangeParts[1]))
			if err1 == nil && err2 == nil {
				if start > end {
					start, end = end, start
				}

				if start < 1 {
					start = 1
				}
				if end >= len(queue) {
					end = len(queue)
				}
				for i := start; i <= end; i++ {
					tracksToRemove = append(tracksToRemove, i)
				}
			}
		} else {
			if val, err := strconv.Atoi(part); err == nil {
				tracksToRemove = append(tracksToRemove, val)
			}
		}
	}

	if len(tracksToRemove) == 0 {
		_, _ = m.ReplyText(c, "Masukin nomor atau rentang lagu yang valid ya.", nil)
		return nil
	}

	uniqueTracks := make(map[int]bool)
	var sortedTracks []int
	for _, t := range tracksToRemove {
		if t > 0 && t <= len(queue) && !uniqueTracks[t] {
			uniqueTracks[t] = true
			sortedTracks = append(sortedTracks, t)
		}
	}

	if len(sortedTracks) == 0 {
		_, _ = m.ReplyText(c, "Gak ada lagu yang valid buat dihapus.", nil)
		return nil
	}

	sort.Slice(sortedTracks, func(i, j int) bool {
		return sortedTracks[i] > sortedTracks[j]
	})

	for _, t := range sortedTracks {
		cache.ChatCache.RemoveTrack(chatID, t)
	}

	var err error
	if len(sortedTracks) == 1 {
		_, err = m.ReplyText(c, fmt.Sprintf("Lagu #%d dihapus oleh %s.", sortedTracks[0], firstName(c, m)), replyOpts)
	} else {
		_, err = m.ReplyText(c, fmt.Sprintf("%d lagu dihapus oleh %s.", len(sortedTracks), firstName(c, m)), replyOpts)
	}
	if err != nil {
		c.Logger.Warnf("send queue removal in chat %d: %v", chatID, err)
	}

	return err
}
