package service

import (
	"SkincareChecker/internal/botcore"
	"SkincareChecker/internal/config"
	"SkincareChecker/internal/db"
	"SkincareChecker/internal/health"
	"SkincareChecker/internal/model"
	"SkincareChecker/internal/server"
	"context"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api"
	"go.uber.org/zap"
	"log"
	"net/http"
	"time"
)

func Run(ctx context.Context, engine *gin.Engine) {
	// first initializations
	initApp()

	portStr := config.InitConfig("APP_PORT")

	log.Printf("Starting server on port:%s", portStr)

	srv := &http.Server{
		Addr:           fmt.Sprintf(":%s", portStr),
		Handler:        engine.Handler(),
		MaxHeaderBytes: 1 << 20,
	}

	botToken := config.InitConfig("TOKEN")

	err := InitGlobalBot(botToken)
	if err != nil {
		zap.S().Errorf("error bot initialization: %v", err)
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(http.ErrServerClosed, err) {
			log.Fatalf(err.Error())
		}
	}()

	log.Printf("Server is running. Waiting for shutdown signal...")
	<-ctx.Done()
	log.Printf("shutting down server ...\n")

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute*3)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server forced shutdown ...")
	}

	log.Printf("server exiting ...")
}

func initLists() error {
	log.Printf("jobs starting")

	start := time.Now()
	err := model.FetchIngredients()
	if err != nil {
		log.Printf("FetchIngredients %v", err)
		return err
	}

	log.Printf("fetch ingredients time %v", time.Since(start))
	log.Printf("jobs ended")
	return nil
}

func InitializeRoutes() *gin.Engine {

	engine := gin.New()

	engine.Use(gin.Recovery())
	engine.Use(LoggerMiddleware())

	healthChecker := engine.Group("")
	healthChecker.GET("/healthz", health.HealthCheck)

	//botGroup := engine.Group("/v1")

	//botGroup.POST("/check", server.GetAll)

	return engine
}

func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Start timer
		start := time.Now()

		// Process request
		c.Next()

		// Stop timer
		end := time.Now()
		latency := end.Sub(start)

		// Log request details
		log.Printf("[GIN] %s - %s %s %d %s",
			c.ClientIP(),
			c.Request.Method,
			c.Request.URL.Path,
			c.Writer.Status(),
			latency,
		)
	}
}

func initApp() {
	err := initLists()
	if err != nil {
		log.Fatalf("lists init failed with %v", err)
	}

	go func() {
		for {
			time.Sleep(24 * time.Hour)
			err = initLists()
			if err != nil {
				log.Fatalf("lists reinit failed with %v", err)
			}
		}
	}()

	defer db.DB.Close()
}

var userLastInput = make(map[int]string)
var userState = make(map[int]string)

func InitBot(token string) (*botcore.Bot, error) {
	botAPI, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, err
	}

	botAPI.Debug = false
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates, err := botAPI.GetUpdatesChan(u)

	var input string

	go func() {
		for update := range updates {
			if update.Message == nil {
				continue
			}

			userID := update.Message.From.ID

			switch update.Message.Text {
			case "/start":
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Выберите опцию из меню 🤓")

				msg.ReplyMarkup = tgbotapi.NewReplyKeyboard(
					tgbotapi.NewKeyboardButtonRow(
						tgbotapi.NewKeyboardButton("🧴 Проверить ингредиенты"),
					),
					tgbotapi.NewKeyboardButtonRow(
						tgbotapi.NewKeyboardButton("ℹ️ Назад"),
					),
				)

				_, err := botcore.TgBot.API.Send(msg)
				if err != nil {
					log.Printf("1 -> error sending message: %v", err)
				}
				delete(userState, userID)

			case "🧴 Проверить ингредиенты":
				input = userLastInput[userID]
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, "Вставьте в поле сообщения ингредиенты на английском языке и нажмите Проверить ингредиенты")

				_, err := botcore.TgBot.API.Send(msg)
				if err != nil {
					log.Printf("2- > error sending message: %v", err)
				}

				userState[userID] = "input"
			case "ℹ️ Назад":
				_, err = botcore.TgBot.API.Send(tgbotapi.NewMessage(update.Message.Chat.ID, "Нажмите /start, чтобы вернуться в главное меню"))
				if err != nil {
					log.Printf("3 -> error sending message for help: %v", err)
				}
				delete(userState, userID)
			default:
				if userState[userID] == "input" {
					// Process and reply
					result, err := server.GetAll(update.Message.Text)
					if err != nil {
						_, err = botcore.TgBot.API.Send(tgbotapi.NewMessage(update.Message.Chat.ID, "Ошибка обработки: "+err.Error()))
						if err != nil {
							log.Printf("4 -> error sending message: %v", err)
						}
					} else {
						if len(result) > 0 {
							_, err = botcore.TgBot.API.Send(tgbotapi.NewMessage(update.Message.Chat.ID, result))
							if err != nil {
								log.Printf("5 -> error sending result message: %v", err)
							}
						} else {
							_, err := botcore.TgBot.API.Send(tgbotapi.NewMessage(update.Message.Chat.ID, "Поздравляю! Состав безопасный! Нажмите 🧴 Проверить ингредиенты."))
							if err != nil {
								return
							}
							if err != nil {
								log.Printf("6 -> error sending empty result message: %v", err)
							}
						}
					}

					// Optional: clear last input
					delete(userLastInput, userID)

				}
				// Don't save if it's a known button (defensive check)
				if isButtonCommand(input) {
					break
				}

				// Otherwise, save user input
				userLastInput[userID] = input

			}

		}

	}()

	return &botcore.Bot{API: botAPI}, nil
}

func InitGlobalBot(token string) error {
	bot, err := InitBot(token)
	if err != nil {
		return err
	}
	botcore.TgBot = bot
	return nil
}

func isButtonCommand(text string) bool {
	switch text {
	case "🧴 Проверить ингредиенты", "🧼 Мои продукты", "ℹ️ Помощь":
		return true
	}
	return false
}
