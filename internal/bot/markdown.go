package bot

import (
	"html"
	"regexp"
	"strings"
)

var (
	// тег — это # после пробела или в начале, так "#" внутри ссылки не заденем
	tagRe = regexp.MustCompile(`(^|\s)(#\p{L}[\p{L}\p{N}_/-]*)`)

	// [текст](https://...) | `код` | **жирный** | [[заметка|подпись]]
	markupRe = regexp.MustCompile("\\[([^\\]]+)\\]\\((https?://[^\\s)]+)\\)" +
		"|`([^`]+)`" +
		"|\\*\\*([^*]+)\\*\\*" +
		"|\\[\\[([^\\]]+)\\]\\]")
)

// taskHTML переводит задачу из Markdown в HTML для Telegram, теги уносит в конец.
// Всё, что пришло из заметки, проходит через EscapeString: на одиноком "<"
// Telegram отказался бы принимать сообщение целиком.
func taskHTML(text string) string {
	var tags []string
	for _, m := range tagRe.FindAllStringSubmatch(text, -1) {
		tags = append(tags, html.EscapeString(m[2]))
	}
	text = strings.TrimSpace(tagRe.ReplaceAllString(text, ""))

	var sb strings.Builder
	last := 0
	for _, m := range markupRe.FindAllStringSubmatchIndex(text, -1) {
		// n-я группа лежит в m[2n]:m[2n+1], -1 значит «не совпала»
		group := func(n int) string { return html.EscapeString(text[m[2*n]:m[2*n+1]]) }

		sb.WriteString(html.EscapeString(text[last:m[0]]))
		switch {
		case m[2] >= 0:
			sb.WriteString(`<a href="` + group(2) + `">` + group(1) + `</a>`)
		case m[6] >= 0:
			sb.WriteString("<code>" + group(3) + "</code>")
		case m[8] >= 0:
			sb.WriteString("<b>" + group(4) + "</b>")
		default:
			name := group(5)
			if _, alias, ok := strings.Cut(name, "|"); ok {
				name = alias
			}
			sb.WriteString(name)
		}
		last = m[1]
	}
	sb.WriteString(html.EscapeString(text[last:]))

	if len(tags) > 0 {
		sb.WriteString("  " + strings.Join(tags, " "))
	}
	return strings.TrimSpace(sb.String())
}
