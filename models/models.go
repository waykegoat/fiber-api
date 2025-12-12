package models

import "time"

type User struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type GuestbookEntry struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	Rating    int       `json:"rating"`
	CreatedAt time.Time `json:"created_at"`
	IsVisible bool      `json:"is_visible"`
}

type Category struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type EntryCategory struct {
	ID         int `json:"id"`
	EntryID    int `json:"entry_id"`
	CategoryID int `json:"category_id"`
}

type Guestbook struct {
	Users           []User           `json:"users"`
	Entries         []GuestbookEntry `json:"entries"`
	Categories      []Category       `json:"categories"`
	EntryCategories []EntryCategory  `json:"entry_categories"`
	NextUserID      int              `json:"next_user_id"`
	NextEntryID     int              `json:"next_entry_id"`
	NextCategoryID  int              `json:"next_category_id"`
	NextEntryCatID  int              `json:"next_entry_cat_id"`
}
