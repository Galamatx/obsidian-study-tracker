package bot

import "time"

// Хочешь свою фразу — просто допиши строку.
var quotes = []string{
	"Lock in.",
	"Nobody cares. Work harder.",
	"Be so good they can't ignore you.",
	"You didn't come this far to only come this far.",
	"Trust the process.",
	"Discipline > motivation.",
	"Work in silence. Let success make the noise.",
	"Stay hard.",
	"Main character energy only.",
	"Do it tired. Do it bored. Just do it.",
	"Your future self is watching.",
	"Less talk, more action.",
	"It's not that deep. Just start.",
	"Delulu is the solulu, but only if you put in the work.",
	"Prove them wrong. Better yet, prove yourself right.",
	"Romanticize the grind.",
	"Rest is part of the plan. Quitting isn't.",
	"One day or day one. You decide.",
	"No one is coming to save you. Get up.",
	"We're so back.",
	"Small steps still move you forward.",
	"If it was easy, everyone would do it.",
	"Get comfortable being uncomfortable.",
	"Do it for the plot.",
	"Hard work beats talent when talent doesn't work hard.",
	"Put the phone down. You know what to do.",
	"Focus on you until the focus is on you.",
	"Glow up, but make it your brain.",
	"Fall in love with the process and the results will come.",
	"You're one locked-in month away from a different life.",
	"Show up, even when you don't feel like it.",
	"Let them sleep on you. Then wake them up.",
	"Started from zero. Still going.",
	"Dream big. Work hard. Stay humble.",
	"Make yourself proud.",
	"Don't stop when you're tired. Stop when you're done.",
	"Excuses don't get results.",
	"Progress, not perfection.",
	"Hustle until your haters ask if you're hiring.",
	"Consistency is the real flex.",
}

// quote выбирает фразу по дате и часу, а не случайно:
// так в течение дня они не повторяются, и тест всегда видит одно и то же.
func quote(now time.Time) string {
	return quotes[(now.YearDay()*8+now.Hour()/2)%len(quotes)]
}
