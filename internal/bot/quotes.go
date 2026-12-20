package bot

import "time"

// Хочешь свою фразу — просто допиши строку.
var quotes = []string{
	"Путь в тысячу ли начинается с первого шага. — Лао-цзы",
	"Глаза боятся, а руки делают.",
	"Talk is cheap. Show me the code. — Линус Торвальдс",
	"Капля камень точит. — Овидий",
	"Petit à petit, l'oiseau fait son nid. (Понемногу птица вьёт гнездо.)",
	"Clear is better than clever. — Роб Пайк, Go Proverbs",
	"Терпение и труд всё перетрут.",
	"Кто начал, тот уже сделал половину. — Гораций",
	"Оқу — инемен құдық қазғандай. (Учиться — как копать колодец иглой.)",
	"Дорогу осилит идущий.",
	"Don't panic. — Go Proverbs",
	"C'est en forgeant qu'on devient forgeron. (Кузнецом становятся, когда куют.)",
	"Москва не сразу строилась.",
	"Errors are values. — Роб Пайк, Go Proverbs",
	"Тише едешь — дальше будешь.",
}

// quote выбирает фразу по дате и часу, а не случайно:
// так в течение дня они не повторяются, и тест всегда видит одно и то же.
func quote(now time.Time) string {
	return quotes[(now.YearDay()*8+now.Hour()/2)%len(quotes)]
}
