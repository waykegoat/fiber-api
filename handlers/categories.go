package handlers

import (
	"strconv"
	"sync"

	"github.com/gofiber/fiber/v2"

	"fiber-api/models"
)

type CategoryHandler struct {
	mu        *sync.RWMutex
	guestbook *models.Guestbook
	saveFunc  func() error
}

func NewCategoryHandler(mu *sync.RWMutex, guestbook *models.Guestbook, saveFunc func() error) *CategoryHandler {
	return &CategoryHandler{
		mu:        mu,
		guestbook: guestbook,
		saveFunc:  saveFunc,
	}
}

func (h *CategoryHandler) GetCategories(c *fiber.Ctx) error {
	h.mu.RLock()
	defer h.mu.RUnlock()

	return c.JSON(h.guestbook.Categories)
}

func (h *CategoryHandler) GetCategory(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Неверный ID"})
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, category := range h.guestbook.Categories {
		if category.ID == id {
			return c.JSON(category)
		}
	}

	return c.Status(404).JSON(fiber.Map{"error": "Категория не найдена"})
}

func (h *CategoryHandler) CreateCategory(c *fiber.Ctx) error {
	var category models.Category
	if err := c.BodyParser(&category); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Неверный формат данных"})
	}

	if category.Name == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Название категории обязательно"})
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	category.ID = h.guestbook.NextCategoryID
	h.guestbook.NextCategoryID++
	h.guestbook.Categories = append(h.guestbook.Categories, category)

	if err := h.saveFunc(); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Ошибка сохранения данных"})
	}

	return c.Status(201).JSON(category)
}

func (h *CategoryHandler) UpdateCategory(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Неверный ID"})
	}

	var updates models.Category
	if err := c.BodyParser(&updates); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Неверный формат данных"})
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	for i, category := range h.guestbook.Categories {
		if category.ID == id {
			if updates.Name != "" {
				h.guestbook.Categories[i].Name = updates.Name
			}
			if updates.Description != "" {
				h.guestbook.Categories[i].Description = updates.Description
			}

			if err := h.saveFunc(); err != nil {
				return c.Status(500).JSON(fiber.Map{"error": "Ошибка сохранения данных"})
			}

			return c.JSON(h.guestbook.Categories[i])
		}
	}

	return c.Status(404).JSON(fiber.Map{"error": "Категория не найдена"})
}

func (h *CategoryHandler) DeleteCategory(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Неверный ID"})
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	for _, ec := range h.guestbook.EntryCategories {
		if ec.CategoryID == id {
			return c.Status(400).JSON(fiber.Map{"error": "Нельзя удалить категорию, которая используется в записях"})
		}
	}

	for i, category := range h.guestbook.Categories {
		if category.ID == id {
			h.guestbook.Categories = append(h.guestbook.Categories[:i], h.guestbook.Categories[i+1:]...)

			if err := h.saveFunc(); err != nil {
				return c.Status(500).JSON(fiber.Map{"error": "Ошибка сохранения данных"})
			}

			return c.JSON(fiber.Map{"message": "Категория удалена"})
		}
	}

	return c.Status(404).JSON(fiber.Map{"error": "Категория не найдена"})
}
