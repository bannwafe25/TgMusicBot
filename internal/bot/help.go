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
	"strings"

	td "github.com/AshokShau/gotdbot"
)

func getHelpCategories() map[string]struct {
	Title   string
	Content string
	Markup  *td.ReplyMarkupInlineKeyboard
} {
	return map[string]struct {
		Title   string
		Content string
		Markup  *td.ReplyMarkupInlineKeyboard
	}{
		"help_user": {
			Title: "Perintah User",
			Content: `<p>Perintah yang bisa dipake semua anggota chat.</p>

<details open>
  <summary>Putar Musik</summary>
  <table bordered striped>
    <tr><th>Perintah</th><th>Deskripsi</th></tr>
    <tr><td><code>/play [song]</code></td><td>Putar musik dari YouTube, Spotify, SoundCloud, dan platform lain yang didukung.</td></tr>
    <tr><td><code>/play</code> without arguments</td><td>Kalau grup lagi kosong, admin bisa muterin sampai 10 lagu dari profil Telegram mereka.</td></tr>
    <tr><td><code>/mix [song]</code></td><td>Bikin playlist mix berisi lagu-lagu yang mirip dari platform yang didukung.</td></tr>
    <tr><td><code>/vplay [song]</code></td><td>Putar video di video chat grup.</td></tr>
    <tr><td><code>/fplay [song]</code></td><td>Putar lagu langsung, lewatin antrean yang sekarang.</td></tr>
    <tr><td><code>/fvplay [song]</code></td><td>Putar video langsung, lewatin antrean yang sekarang.</td></tr>
  </table>
</details>

<details>
  <summary>Umum</summary>
  <table bordered striped>
    <tr><th>Perintah</th><th>Deskripsi</th></tr>
    <tr><td><code>/start</code></td><td>Nyalain bot atau cek bot lagi online apa nggak.</td></tr>
    <tr><td><code>/help</code></td><td>Buka menu bantuan interaktif.</td></tr>
    <tr><td><code>/ping</code></td><td>Nampilin waktu respon bot dan info sistem.</td></tr>
    <tr><td><code>/privacy</code></td><td>Liat kebijakan privasi bot.</td></tr>
    <tr><td><code>/queue</code></td><td>Nampilin antrean musik yang lagi diputar.</td></tr>
  </table>
</details>`,
			Markup: utils.BackHelpMenuKeyboard(),
		},
		"help_admin": {
			Title: "Perintah Admin",
			Content: `<p>Perintah khusus admin grup dan user yang udah diizinkan.</p>

<details open>
  <summary>Kontrol Pemutar</summary>
  <table bordered striped>
    <tr><th>Perintah</th><th>Deskripsi</th></tr>
    <tr><td><code>/skip</code></td><td>Lewatin lagu yang lagi diputar.</td></tr>
    <tr><td><code>/pause</code></td><td>Jeda pemutar.</td></tr>
    <tr><td><code>/resume</code></td><td>Lanjutin pemutar.</td></tr>
    <tr><td><code>/seek [seconds]</code></td><td>Lompat ke posisi tertentu di lagu yang lagi diputar.</td></tr>
    <tr><td><code>/mute</code></td><td>Bisukan audio voice chat.</td></tr>
    <tr><td><code>/unmute</code></td><td>Nyalain lagi audio voice chat.</td></tr>
  </table>
</details>

<details>
  <summary>Antrean & Akses</summary>
  <table bordered striped>
    <tr><th>Perintah</th><th>Deskripsi</th></tr>
    <tr><td><code>/remove [index]</code></td><td>Hapus lagu dari antrean sesuai nomornya.</td></tr>
    <tr><td><code>/loop [0-10]</code></td><td>Ulangin lagu yang sekarang sebanyak jumlah yang ditentuin.</td></tr>
    <tr><td><code>/auth</code></td><td>Izinkan user pake perintah admin.</td></tr>
    <tr><td><code>/unauth</code></td><td>Cabut izin user.</td></tr>
    <tr><td><code>/authlist</code></td><td>Tampilin semua user yang diizinkan di chat ini.</td></tr>
    <tr><td><code>/join [link]</code></td><td>Masukin akun asisten ke grup (kalau kosong, link-nya dibikin otomatis).</td></tr>
    <tr><td><code>/reload</code></td><td>Refresh cache admin dan link invite.</td></tr>
  </table>
</details>`,
			Markup: utils.BackHelpMenuKeyboard(),
		},
		"help_devs": {
			Title: "Perintah Developer",
			Content: `<p>Perintah khusus developer dan maintainer bot.</p>

<details open>
  <summary>Sistem</summary>
  <table bordered striped>
    <tr><th>Perintah</th><th>Deskripsi</th></tr>
    <tr><td><code>/stats</code></td><td>Nampilin statistik bot, hosting, dan database.</td></tr>
    <tr><td><code>/av</code></td><td>Liat semua voice chat & video chat yang aktif.</td></tr>
    <tr><td><code>/clearass</code></td><td>Putusin dan bersihin semua klien asisten yang aktif.</td></tr>
    <tr><td><code>/leaveall</code></td><td>Putusin asisten dari semua chat yang aktif.</td></tr>
    <tr><td><code>/logger</code></td><td>Liat konfigurasi logging yang sekarang.</td></tr>
  </table>
</details>`,
			Markup: utils.BackHelpMenuKeyboard(),
		},
		"help_owner": {
			Title: "Perintah Owner Grup",
			Content: `<p>Pengaturan yang cuma bisa diubah sama owner grup.</p>

<details open>
  <summary>Pengaturan Grup</summary>
  <table bordered striped>
    <tr><th>Perintah</th><th>Deskripsi</th></tr>
    <tr><td><code>/settings</code></td><td>Atur pengaturan grup, termasuk mode putar, mode admin, hapus perintah, auto-delete pesan bot (2–7 menit), dan bahasa.</td></tr>
  </table>
</details>`,
			Markup: utils.BackHelpMenuKeyboard(),
		},
		"help_playlist": {
			Title: "Perintah Playlist",
			Content: `<p>Bikin, atur, dan kelola playlist pribadi lu.</p>

<details open>
  <summary>Kelola Playlist</summary>
  <table bordered striped>
    <tr><th>Perintah</th><th>Deskripsi</th></tr>
    <tr><td><code>/createplaylist</code></td><td>Bikin playlist baru.</td></tr>
    <tr><td><code>/deleteplaylist</code></td><td>Hapus salah satu playlist lu.</td></tr>
    <tr><td><code>/addtoplaylist</code></td><td>Tambahin lagu ke playlist.</td></tr>
    <tr><td><code>/removefromplaylist</code></td><td>Hapus lagu dari playlist.</td></tr>
    <tr><td><code>/playlistinfo</code></td><td>Liat info sebuah playlist.</td></tr>
    <tr><td><code>/myplaylists</code></td><td>Tampilin semua playlist lu.</td></tr>
  </table>
</details>`,
			Markup: utils.BackHelpMenuKeyboard(),
		},
		"help_autoplay": {
			Title: "Perintah Autoplay",
			Content: `<p>Lanjutin musik otomatis pake lagu rekomendasi.</p>

<details open>
  <summary>Autoplay</summary>
  <table bordered striped>
    <tr><th>Perintah</th><th>Deskripsi</th></tr>
    <tr><td><code>/autoplay</code></td><td>Nyalain atau matiin autoplay. Kalau nyala, lagu rekomendasi bakal otomatis masuk antrean pas musik abis.</td></tr>
  </table>
</details>`,
			Markup: utils.BackHelpMenuKeyboard(),
		},
	}
}

func helpCallbackHandler(c *td.Client, cb *td.UpdateNewCallbackQuery) error {
	data := cb.DataString()

	user, err := c.GetUser(cb.SenderUserId)
	if err != nil {
		user = &td.User{FirstName: "User", Id: cb.SenderUserId}
	}

	helpCategories := getHelpCategories()

	if strings.Contains(data, "help_all") {
		_ = cb.Answer(c, "Buka menu bantuan...", nil)
		name := user.FirstName
		if name == "" || name == "Unknown" {
			name = "Bro"
		}
		html := fmt.Sprintf(
			"<h3>Halo, %s! 👋</h3>\n"+
				"<p><b>%s</b> adalah bot musik yang cepat, stabil, dan lengkap fitur buat voice chat & video chat Telegram.</p>\n"+
				"<p><b>Platform yang didukung:</b> YouTube, Spotify, Apple Music, SoundCloud, Deezer, Twitch, dan banyak lagi.</p>\n"+
				"<p>Pilih kategori yang mau lu tanyain di bawah ini.</p>"+
				"<tg-button-row align=\"center\"><tg-button type=\"callback_data\" data=\"help_user\" style=\"default\">User</tg-button>"+
				"<tg-button type=\"callback_data\" data=\"help_admin\" style=\"default\">Admin</tg-button>"+
				"<tg-button type=\"callback_data\" data=\"help_owner\" style=\"default\">Owner</tg-button></tg-button-row>"+
				"<tg-button-row align=\"center\"><tg-button type=\"callback_data\" data=\"help_playlist\" style=\"default\">Playlist</tg-button>"+
				"<tg-button type=\"callback_data\" data=\"help_devs\" style=\"default\">Devs</tg-button>"+
				"<tg-button type=\"callback_data\" data=\"help_autoplay\" style=\"default\">Autoplay</tg-button></tg-button-row>"+
				"<tg-button-row align=\"center\"><tg-button type=\"callback_data\" data=\"help_back\" style=\"primary\">Beranda</tg-button>"+
				"<tg-button type=\"callback_data\" data=\"vcplay_close\" style=\"danger\">Tutup</tg-button></tg-button-row>",
			name,
			c.Me().FirstName,
		)
		// edit rich; kalau gagal, hapus + kirim kartu rich baru
		richMessage := &td.InputRichMessage{
			Source: &td.RichMessageSourceHtml{Text: html},
		}
		if _, err := c.EditRichMessage(cb.ChatId, cb.MessageId, richMessage, &td.EditRichMessageOpts{}); err != nil {
			log.Printf("rich help edit failed in chat %d: %v, resending", cb.ChatId, err)
			_ = c.DeleteMessages(cb.ChatId, []int64{cb.MessageId}, &td.DeleteMessagesOpts{Revoke: true})
			if _, sendErr := c.SendRichMessageHTML(cb.ChatId, html, &td.SendRichTextOpts{}); sendErr != nil {
				log.Printf("rich help resend failed in chat %d: %v", cb.ChatId, sendErr)
			}
		}
		return nil
	}

	if strings.Contains(data, "help_back") {
		_ = cb.Answer(c, "Balik ke menu utama...", nil)

		name := user.FirstName
		if name == "" || name == "Unknown" {
			name = "Bro"
		}
		textBody := fmt.Sprintf(
			"<h3>Halo, %s! 👋</h3>\n"+
				"<p><b>%s</b> bisa muterin musik dan video kualitas tinggi langsung di voice chat & video chat Telegram.</p>\n"+
				"<p><b>Platform yang didukung:</b> YouTube, Spotify, Apple Music, SoundCloud, Deezer, Twitch, dan banyak lagi.</p>\n"+
				"<p>Pake tombol di bawah buat nambahin bot ke grup lu atau liat-liat perintah yang tersedia.</p>"+
				"<tg-button-row align=\"stretch\"><tg-button type=\"url\" url=\"https://t.me/%s?startgroup=true\" style=\"primary\">➕ Tambah Gue ke Group Lu</tg-button></tg-button-row>"+
				"<tg-button-row align=\"center\"><tg-button type=\"callback_data\" data=\"help_all\" style=\"default\">🆘 Bantuan</tg-button></tg-button-row>"+
				"<tg-button-row align=\"center\"><tg-button type=\"url\" url=\"%s\" style=\"default\">Update ↗</tg-button>"+
				"<tg-button type=\"url\" url=\"%s\" style=\"default\">Grup ↗</tg-button></tg-button-row>"+
				"<tg-button-row align=\"center\"><tg-button type=\"url\" url=\"https://github.com/AshokShau/TgMusicBot\" style=\"primary\">💻 Kode Sumber ↗</tg-button></tg-button-row>",
			name,
			c.Me().FirstName,
			c.Me().Usernames.EditableUsername,
			config.SupportChannel,
			config.SupportGroup,
		)

		richMessage := &td.InputRichMessage{
			Source: &td.RichMessageSourceHtml{Text: textBody},
		}
		if _, err := c.EditRichMessage(cb.ChatId, cb.MessageId, richMessage, &td.EditRichMessageOpts{}); err != nil {
			log.Printf("rich help_back edit failed in chat %d: %v, resending", cb.ChatId, err)
			_ = c.DeleteMessages(cb.ChatId, []int64{cb.MessageId}, &td.DeleteMessagesOpts{Revoke: true})
			if _, sendErr := c.SendRichMessageHTML(cb.ChatId, textBody, &td.SendRichTextOpts{}); sendErr != nil {
				log.Printf("rich help_back resend failed in chat %d: %v", cb.ChatId, sendErr)
			}
		}
		return nil
	}

	if category, ok := helpCategories[data]; ok {
		_ = cb.Answer(c, category.Title, nil)
		response := fmt.Sprintf("<h3>%s</h3>\n\n%s\n\n<i>Pake tombol di bawah buat balik.</i>"+
			"<tg-button-row align=\"center\"><tg-button type=\"callback_data\" data=\"help_all\" style=\"default\">🆘 Bantuan</tg-button>"+
			"<tg-button type=\"callback_data\" data=\"help_back\" style=\"primary\">Beranda</tg-button></tg-button-row>"+
			"<tg-button-row align=\"center\"><tg-button type=\"callback_data\" data=\"vcplay_close\" style=\"danger\">Tutup</tg-button>"+
			"<tg-button type=\"url\" url=\"https://github.com/AshokShau/TgMusicBot\" style=\"primary\">💻 Kode Sumber ↗</tg-button></tg-button-row>",
			category.Title, category.Content)
		richMessage := &td.InputRichMessage{
			Source: &td.RichMessageSourceHtml{
				Text: response,
			},
		}
		if _, err := c.EditRichMessage(cb.ChatId, cb.MessageId, richMessage, &td.EditRichMessageOpts{}); err != nil {
			log.Printf("rich help category edit failed in chat %d: %v", cb.ChatId, err)
		}
		return nil
	}

	_ = cb.Answer(c, "Kategori bantuan gak dikenal.", &td.CallbackAnswerOpts{ShowAlert: true})
	return nil
}
