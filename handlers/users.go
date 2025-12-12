package handlers

import (
	"strconv"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"

	"fiber-api/models"
)

type UserHandler struct {
	mu        *sync.RWMutex
	guestbook *models.Guestbook
	saveFunc  func() error
}

func NewUserHandler(mu *sync.RWMutex, guestbook *models.Guestbook, saveFunc func() error) *UserHandler {
	return &UserHandler{
		mu:        mu,
		guestbook: guestbook,
		saveFunc:  saveFunc,
	}
}

func (h *UserHandler) GetUsers(c *fiber.Ctx) error {
	h.mu.RLock()
	defer h.mu.RUnlock()

	return c.JSON(h.guestbook.Users)
}

func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Неверный ID"})
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, user := range h.guestbook.Users {
		if user.ID == id {
			return c.JSON(user)
		}
	}

	return c.Status(404).JSON(fiber.Map{"error": "Пользователь не найден"})
}

func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var user models.User
	if err := c.BodyParser(&user); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Неверный формат данных"})
	}

	if user.Username == "" || user.Email == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Имя пользователя и email обязательны"})
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	for _, u := range h.guestbook.Users {
		if u.Email == user.Email {
			return c.Status(400).JSON(fiber.Map{"error": "Пользователь с таким email уже существует"})
		}
	}

	user.ID = h.guestbook.NextUserID
	h.guestbook.NextUserID++
	user.CreatedAt = time.Now()
	h.guestbook.Users = append(h.guestbook.Users, user)

	if err := h.saveFunc(); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Ошибка сохранения данных"})
	}

	return c.Status(201).JSON(user)
}

func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Неверный ID"})
	}

	var updates models.User
	if err := c.BodyParser(&updates); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Неверный формат данных"})
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	for i, user := range h.guestbook.Users {
		if user.ID == id {
			if updates.Username != "" {
				h.guestbook.Users[i].Username = updates.Username
			}
			if updates.Email != "" {

				for j, u := range h.guestbook.Users {
					if i != j && u.Email == updates.Email {
						return c.Status(400).JSON(fiber.Map{"error": "Пользователь с таким email уже существует"})
					}
				}
				h.guestbook.Users[i].Email = updates.Email
			}

			if err := h.saveFunc(); err != nil {
				return c.Status(500).JSON(fiber.Map{"error": "Ошибка сохранения данных"})
			}

			return c.JSON(h.guestbook.Users[i])
		}
	}

	return c.Status(404).JSON(fiber.Map{"error": "Пользователь не найден"})
}

func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Неверный ID"})
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	for _, entry := range h.guestbook.Entries {
		if entry.UserID == id {
			return c.Status(400).JSON(fiber.Map{"error": "Нельзя удалить пользователя с записями"})
		}
	}

	for i, user := range h.guestbook.Users {
		if user.ID == id {
			h.guestbook.Users = append(h.guestbook.Users[:i], h.guestbook.Users[i+1:]...)

			if err := h.saveFunc(); err != nil {
				return c.Status(500).JSON(fiber.Map{"error": "Ошибка сохранения данных"})
			}

			return c.JSON(fiber.Map{"message": "Пользователь удален"})
		}
	}

	return c.Status(404).JSON(fiber.Map{"error": "Пользователь не найден"})
}
