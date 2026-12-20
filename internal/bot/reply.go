package bot

import "github.com/go-telegram/bot/models"

// reply — готовый ответ: текст в HTML и кнопки под ним.
type reply struct {
	text    string
	buttons [][]button // строки кнопок
}

type button struct {
	label string
	data  string // вернётся к нам, когда нажмут; Telegram разрешает до 64 байт
}

func (r reply) markup() models.ReplyMarkup {
	if len(r.buttons) == 0 {
		return nil
	}
	rows := make([][]models.InlineKeyboardButton, 0, len(r.buttons))
	for _, row := range r.buttons {
		var line []models.InlineKeyboardButton
		for _, b := range row {
			line = append(line, models.InlineKeyboardButton{Text: b.label, CallbackData: b.data})
		}
		rows = append(rows, line)
	}
	return &models.InlineKeyboardMarkup{InlineKeyboard: rows}
}
