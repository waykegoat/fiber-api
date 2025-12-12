package main

import (
	"encoding/json"
	"log"
	"os"
	"sync"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"

	"fiber-api/handlers"
	"fiber-api/models"
)

var (
	guestbook *models.Guestbook
	mu        sync.RWMutex
	dataFile  = "guestbook.json"
)

func main() {

	if err := loadData(); err != nil {
		log.Fatalf("Ошибка загрузки данных: %v", err)
	}

	userHandler := handlers.NewUserHandler(&mu, guestbook, saveData)
	entryHandler := handlers.NewEntryHandler(&mu, guestbook, saveData)
	categoryHandler := handlers.NewCategoryHandler(&mu, guestbook, saveData)

	app := fiber.New()

	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept",
	}))

	app.Get("/api/users", userHandler.GetUsers)
	app.Get("/api/users/:id", userHandler.GetUser)
	app.Post("/api/users", userHandler.CreateUser)
	app.Put("/api/users/:id", userHandler.UpdateUser)
	app.Delete("/api/users/:id", userHandler.DeleteUser)

	app.Get("/api/entries", entryHandler.GetEntries)
	app.Get("/api/entries/:id", entryHandler.GetEntry)
	app.Post("/api/entries", entryHandler.CreateEntry)
	app.Put("/api/entries/:id", entryHandler.UpdateEntry)
	app.Delete("/api/entries/:id", entryHandler.DeleteEntry)

	app.Get("/api/categories", categoryHandler.GetCategories)
	app.Get("/api/categories/:id", categoryHandler.GetCategory)
	app.Post("/api/categories", categoryHandler.CreateCategory)
	app.Put("/api/categories/:id", categoryHandler.UpdateCategory)
	app.Delete("/api/categories/:id", categoryHandler.DeleteCategory)

	app.Post("/api/entries/:entryId/categories/:categoryId", entryHandler.AssignCategory)
	app.Delete("/api/entries/:entryId/categories/:categoryId", entryHandler.RemoveCategory)
	app.Get("/api/entries/:entryId/categories", entryHandler.GetEntryCategories)

	app.Get("/api/stats", getStats)

	app.Get("/api/search/entries", entryHandler.SearchEntries)

	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"name":    "Guestbook API",
			"version": "1.0",
			"endpoints": fiber.Map{
				"users":      "/api/users",
				"entries":    "/api/entries",
				"categories": "/api/categories",
				"stats":      "/api/stats",
				"search":     "/api/search/entries?q=текст",
			},
		})
	})

	log.Println("API запущено на http://localhost:3000")
	app.Listen(":3000")
}

func loadData() error {
	mu.Lock()
	defer mu.Unlock()

	data, err := os.ReadFile(dataFile)
	if err != nil {
		if os.IsNotExist(err) {

			guestbook = &models.Guestbook{
				Users:           []models.User{},
				Entries:         []models.GuestbookEntry{},
				Categories:      []models.Category{},
				EntryCategories: []models.EntryCategory{},
				NextUserID:      1,
				NextEntryID:     1,
				NextCategoryID:  1,
				NextEntryCatID:  1,
			}
			return saveData()
		}
		return err
	}

	if err := json.Unmarshal(data, &guestbook); err != nil {
		return err
	}

	return nil
}

func saveData() error {
	mu.RLock()
	defer mu.RUnlock()

	data, err := json.MarshalIndent(guestbook, "", "  ")
	if err != nil {
		return err
	}

	if err := os.WriteFile(dataFile, data, 0644); err != nil {
		return err
	}

	return nil
}

func getStats(c *fiber.Ctx) error {
	mu.RLock()
	defer mu.RUnlock()

	stats := fiber.Map{
		"total_users":      len(guestbook.Users),
		"total_entries":    len(guestbook.Entries),
		"total_categories": len(guestbook.Categories),
		"entries_by_rating": fiber.Map{
			"1": 0, "2": 0, "3": 0, "4": 0, "5": 0,
		},
		"visible_entries": 0,
		"hidden_entries":  0,
	}

	for _, entry := range guestbook.Entries {

		ratingKey := "5"
		if entry.Rating >= 1 && entry.Rating <= 5 {
			ratingKey = string(rune('0' + entry.Rating))
		}
		stats["entries_by_rating"].(fiber.Map)[ratingKey] = stats["entries_by_rating"].(fiber.Map)[ratingKey].(int) + 1

		if entry.IsVisible {
			stats["visible_entries"] = stats["visible_entries"].(int) + 1
		} else {
			stats["hidden_entries"] = stats["hidden_entries"].(int) + 1
		}
	}

	return c.JSON(stats)
}
