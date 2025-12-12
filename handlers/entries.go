package handlers

import (
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"

	"fiber-api/models"
)

type EntryHandler struct {
	mu        *sync.RWMutex
	guestbook *models.Guestbook
	saveFunc  func() error
}

func NewEntryHandler(mu *sync.RWMutex, guestbook *models.Guestbook, saveFunc func() error) *EntryHandler {
	return &EntryHandler{
		mu:        mu,
		guestbook: guestbook,
		saveFunc:  saveFunc,
	}
}

func (h *EntryHandler) GetEntries(c *fiber.Ctx) error {
	h.mu.RLock()
	defer h.mu.RUnlock()

	type EntryWithUser struct {
		models.GuestbookEntry
		Username string `json:"username"`
	}

	result := make([]EntryWithUser, len(h.guestbook.Entries))
	for i, entry := range h.guestbook.Entries {
		result[i] = EntryWithUser{
			GuestbookEntry: entry,
			Username:       "Неизвестный",
		}

		for _, user := range h.guestbook.Users {
			if user.ID == entry.UserID {
				result[i].Username = user.Username
				break
			}
		}
	}

	return c.JSON(result)
}

func (h *EntryHandler) GetEntry(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Неверный ID"})
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, entry := range h.guestbook.Entries {
		if entry.ID == id {
			type EntryWithUser struct {
				models.GuestbookEntry
				Username string `json:"username"`
				Email    string `json:"email"`
			}

			result := EntryWithUser{GuestbookEntry: entry}
			for _, user := range h.guestbook.Users {
				if user.ID == entry.UserID {
					result.Username = user.Username
					result.Email = user.Email
					break
				}
			}

			type FullEntry struct {
				EntryWithUser
				Categories []models.Category `json:"categories"`
			}

			fullResult := FullEntry{EntryWithUser: result}
			for _, ec := range h.guestbook.EntryCategories {
				if ec.EntryID == id {
					for _, cat := range h.guestbook.Categories {
						if cat.ID == ec.CategoryID {
							fullResult.Categories = append(fullResult.Categories, cat)
						}
					}
				}
			}

			return c.JSON(fullResult)
		}
	}

	return c.Status(404).JSON(fiber.Map{"error": "Запись не найдена"})
}

func (h *EntryHandler) CreateEntry(c *fiber.Ctx) error {
	var entry models.GuestbookEntry
	if err := c.BodyParser(&entry); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Неверный формат данных"})
	}

	if entry.UserID == 0 || entry.Title == "" || entry.Message == "" {
		return c.Status(400).JSON(fiber.Map{"error": "UserID, заголовок и сообщение обязательны"})
	}

	if entry.Rating < 1 || entry.Rating > 5 {
		return c.Status(400).JSON(fiber.Map{"error": "Рейтинг должен быть от 1 до 5"})
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	userExists := false
	for _, user := range h.guestbook.Users {
		if user.ID == entry.UserID {
			userExists = true
			break
		}
	}

	if !userExists {
		return c.Status(400).JSON(fiber.Map{"error": "Пользователь не существует"})
	}

	entry.ID = h.guestbook.NextEntryID
	h.guestbook.NextEntryID++
	entry.CreatedAt = time.Now()
	entry.IsVisible = true
	h.guestbook.Entries = append(h.guestbook.Entries, entry)

	if err := h.saveFunc(); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Ошибка сохранения данных"})
	}

	return c.Status(201).JSON(entry)
}

func (h *EntryHandler) UpdateEntry(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Неверный ID"})
	}

	var updates models.GuestbookEntry
	if err := c.BodyParser(&updates); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Неверный формат данных"})
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	for i, entry := range h.guestbook.Entries {
		if entry.ID == id {
			if updates.Title != "" {
				h.guestbook.Entries[i].Title = updates.Title
			}
			if updates.Message != "" {
				h.guestbook.Entries[i].Message = updates.Message
			}
			if updates.Rating >= 1 && updates.Rating <= 5 {
				h.guestbook.Entries[i].Rating = updates.Rating
			}
			if updates.IsVisible != entry.IsVisible {
				h.guestbook.Entries[i].IsVisible = updates.IsVisible
			}
			if updates.UserID != 0 && updates.UserID != entry.UserID {

				userExists := false
				for _, user := range h.guestbook.Users {
					if user.ID == updates.UserID {
						userExists = true
						break
					}
				}
				if userExists {
					h.guestbook.Entries[i].UserID = updates.UserID
				}
			}

			if err := h.saveFunc(); err != nil {
				return c.Status(500).JSON(fiber.Map{"error": "Ошибка сохранения данных"})
			}

			return c.JSON(h.guestbook.Entries[i])
		}
	}

	return c.Status(404).JSON(fiber.Map{"error": "Запись не найдена"})
}

func (h *EntryHandler) DeleteEntry(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Неверный ID"})
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	for i, entry := range h.guestbook.Entries {
		if entry.ID == id {
			h.guestbook.Entries = append(h.guestbook.Entries[:i], h.guestbook.Entries[i+1:]...)

			var newEntryCats []models.EntryCategory
			for _, ec := range h.guestbook.EntryCategories {
				if ec.EntryID != id {
					newEntryCats = append(newEntryCats, ec)
				}
			}
			h.guestbook.EntryCategories = newEntryCats

			if err := h.saveFunc(); err != nil {
				return c.Status(500).JSON(fiber.Map{"error": "Ошибка сохранения данных"})
			}

			return c.JSON(fiber.Map{"message": "Запись удалена"})
		}
	}

	return c.Status(404).JSON(fiber.Map{"error": "Запись не найдена"})
}

func (h *EntryHandler) AssignCategory(c *fiber.Ctx) error {
	entryID, err1 := strconv.Atoi(c.Params("entryId"))
	categoryID, err2 := strconv.Atoi(c.Params("categoryId"))
	if err1 != nil || err2 != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Неверные ID"})
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	entryExists := false
	categoryExists := false
	for _, entry := range h.guestbook.Entries {
		if entry.ID == entryID {
			entryExists = true
			break
		}
	}
	for _, category := range h.guestbook.Categories {
		if category.ID == categoryID {
			categoryExists = true
			break
		}
	}

	if !entryExists || !categoryExists {
		return c.Status(404).JSON(fiber.Map{"error": "Запись или категория не найдены"})
	}

	for _, ec := range h.guestbook.EntryCategories {
		if ec.EntryID == entryID && ec.CategoryID == categoryID {
			return c.Status(400).JSON(fiber.Map{"error": "Категория уже назначена этой записи"})
		}
	}

	newEC := models.EntryCategory{
		ID:         h.guestbook.NextEntryCatID,
		EntryID:    entryID,
		CategoryID: categoryID,
	}
	h.guestbook.NextEntryCatID++
	h.guestbook.EntryCategories = append(h.guestbook.EntryCategories, newEC)

	if err := h.saveFunc(); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Ошибка сохранения данных"})
	}

	return c.Status(201).JSON(fiber.Map{"message": "Категория назначена записи"})
}

func (h *EntryHandler) RemoveCategory(c *fiber.Ctx) error {
	entryID, err1 := strconv.Atoi(c.Params("entryId"))
	categoryID, err2 := strconv.Atoi(c.Params("categoryId"))
	if err1 != nil || err2 != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Неверные ID"})
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	for i, ec := range h.guestbook.EntryCategories {
		if ec.EntryID == entryID && ec.CategoryID == categoryID {
			h.guestbook.EntryCategories = append(h.guestbook.EntryCategories[:i], h.guestbook.EntryCategories[i+1:]...)

			if err := h.saveFunc(); err != nil {
				return c.Status(500).JSON(fiber.Map{"error": "Ошибка сохранения данных"})
			}

			return c.JSON(fiber.Map{"message": "Связь удалена"})
		}
	}

	return c.Status(404).JSON(fiber.Map{"error": "Связь не найдена"})
}

func (h *EntryHandler) GetEntryCategories(c *fiber.Ctx) error {
	entryID, err := strconv.Atoi(c.Params("entryId"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Неверный ID записи"})
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	var categories []models.Category
	for _, ec := range h.guestbook.EntryCategories {
		if ec.EntryID == entryID {
			for _, cat := range h.guestbook.Categories {
				if cat.ID == ec.CategoryID {
					categories = append(categories, cat)
				}
			}
		}
	}

	return c.JSON(categories)
}

func (h *EntryHandler) SearchEntries(c *fiber.Ctx) error {
	query := c.Query("q")
	if query == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Поисковый запрос обязателен"})
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	var results []models.GuestbookEntry
	for _, entry := range h.guestbook.Entries {
		if strings.Contains(strings.ToLower(entry.Title), strings.ToLower(query)) ||
			strings.Contains(strings.ToLower(entry.Message), strings.ToLower(query)) {
			results = append(results, entry)
		}
	}

	return c.JSON(results)
}
