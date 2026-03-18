package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"tgbot/internal/httpapi"
	"tgbot/internal/service"
	"tgbot/internal/settings"
	"tgbot/internal/telegram"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
	botToken := os.Getenv("BOT_TOKEN")
	if botToken == "" {
		log.Fatal("BOT_TOKEN is required")
	}

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("DB_DSN is required")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	dbCtx, dbCancel := context.WithTimeout(ctx, 10*time.Second)
	defer dbCancel()

	db := settings.StartDataBase(dsn, dbCtx)
	defer db.Close()

	nutritionService := service.NewNutritionService(db)
	workoutService := service.NewWorkoutService(db)
	tgHandler := telegram.NewHandler(ctx, db, nutritionService, workoutService)

	apiServer := httpapi.NewServer(db, nutritionService, workoutService)
	httpPort := os.Getenv("APP_PORT")
	if httpPort == "" {
		httpPort = "8080"
	}
	httpSrv := &http.Server{
		Addr:    ":" + httpPort,
		Handler: apiServer.Handler(),
	}
	go func() {
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("http server error: %v", err)
		}
	}()

	bot, err := tgbotapi.NewBotAPI(botToken)
	if err != nil {
		log.Fatalf("failed to init bot: %v", err)
	}

	if err := telegram.RegisterCommands(bot); err != nil {
		log.Printf("failed to register telegram commands: %v", err)
	}

	log.Printf("Authorized on account %s", bot.Self.UserName)

	updatesConfig := tgbotapi.NewUpdate(0)
	updatesConfig.Timeout = 60
	updatesConfig.AllowedUpdates = []string{"message", "callback_query"}
	updates := bot.GetUpdatesChan(updatesConfig)

	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-signalCh
		cancel()
	}()

	mainMenu := tgHandler.MainMenuKeyboard()

	go func() {
		ticker := time.NewTicker(6 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				cutoff := time.Now().Add(-7 * 24 * time.Hour)
				deleted, cleanupErr := db.DeleteExpiredTelegramSessions(ctx, cutoff)
				if cleanupErr != nil {
					log.Printf("failed to cleanup telegram sessions: %v", cleanupErr)
					continue
				}
				if deleted > 0 {
					log.Printf("cleanup telegram sessions: deleted=%d", deleted)
				}
			}
		}
	}()

	for {
		select {
		case <-ctx.Done():
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
			_ = httpSrv.Shutdown(shutdownCtx)
			shutdownCancel()
			log.Println("shutdown requested")
			return
		case update := <-updates:
			if update.CallbackQuery != nil {
				response, chatID := tgHandler.HandleCallbackQuery(update.CallbackQuery)
				callback := tgbotapi.NewCallback(update.CallbackQuery.ID, "ok")
				_, _ = bot.Request(callback)

				msg := tgbotapi.NewMessage(chatID, response)
				if keyboard := tgHandler.BuildFlowKeyboard(chatID); keyboard != nil {
					msg.ReplyMarkup = keyboard
				} else {
					msg.ReplyMarkup = mainMenu
				}
				if _, sendErr := bot.Send(msg); sendErr != nil {
					log.Printf("send error: %v", sendErr)
				}
				continue
			}

			if update.Message == nil {
				continue
			}

			response := tgHandler.HandleMessage(update.Message)
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, response)
			if keyboard := tgHandler.BuildFlowKeyboard(update.Message.Chat.ID); keyboard != nil {
				msg.ReplyMarkup = keyboard
			} else {
				msg.ReplyMarkup = mainMenu
			}
			if _, sendErr := bot.Send(msg); sendErr != nil {
				log.Printf("send error: %v", sendErr)
			}
		}
	}
}
