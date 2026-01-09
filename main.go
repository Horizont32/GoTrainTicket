package main

import (
	"log"

	"github.com/horizont32/TicketAssistantBot/config"
	tele "gopkg.in/telebot.v4"
)

func main() {

	settings := config.LoadSettings()

	botSettings := tele.Settings{
		Token: settings.TG_BOT_TOKEN,
	}
	bot, err := tele.NewBot(botSettings)
	if err != nil {
		log.Fatal(err)
	}

	bot.Handle("/start", startHandler)

	log.Println("Starting bot...")
	bot.Start()
}

func startHandler(c tele.Context) error {
	text := `👋 Привет! Я бот для мониторинга билетов РЖД.

*Команды:*
/monitor <поезд> <откуда> <куда> <тип> <дата> - запустить мониторинг на 8 часов
/list - список активных подписок
/stop <поезд> - остановить мониторинг

*Типы вагонов:* СВ, Купе, Плацкарт, Сидячий
*Формат даты:* 31.12.2025

*Пример:*
/monitor 002А Москва СПб Купе 15.01.2026`

	return c.Send(text, &tele.SendOptions{ParseMode: tele.ModeMarkdown})
}
