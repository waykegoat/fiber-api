package storage

import (
    "encoding/json"
    "fmt"
    "os"
    "guestbook/models"
)

const dataFile = "guestbook.json"

func LoadData() (*models.Guestbook, error) {
    var guestbook models.Guestbook
    
    data, err := os.ReadFile(dataFile)
    if err != nil {
        if os.IsNotExist(err) {
            return &models.Guestbook{
                Users:           []models.User{},
                Entries:         []models.GuestbookEntry{},
                Categories:      []models.Category{},
                EntryCategories: []models.EntryCategory{},
                NextUserID:      1,
                NextEntryID:     1,
                NextCategoryID:  1,
                NextEntryCatID:  1,
            }, nil
        }
        return nil, err
    }
    
    err = json.Unmarshal(data, &guestbook)
    if err != nil {
        return nil, err
    }
    
    return &guestbook, nil
}

func SaveData(guestbook *models.Guestbook) error {
    data, err := json.MarshalIndent(guestbook, "", "  ")
    if err != nil {
        return err
    }
    
    err = os.WriteFile(dataFile, data, 0644)
    if err != nil {
        return err
    }
    
    return nil
}

func DisplayAllData(guestbook *models.Guestbook) {
    fmt.Println("\n=== ВСЕ ДАННЫЕ ===")
    
    fmt.Println("\n--- ПОЛЬЗОВАТЕЛИ ---")
    for _, user := range guestbook.Users {
        fmt.Printf("ID: %d, Имя: %s, Email: %s\n", user.ID, user.Username, user.Email)
    }
    
    fmt.Println("\n--- ЗАПИСИ ---")
    for _, entry := range guestbook.Entries {
        user := findUserByID(guestbook, entry.UserID)
        userName := "Неизвестный"
        if user != nil {
            userName = user.Username
        }
        fmt.Printf("ID: %d, Пользователь: %s, Заголовок: %s, Оценка: %d\n", 
            entry.ID, userName, entry.Title, entry.Rating)
    }
    
    fmt.Println("\n--- КАТЕГОРИИ ---")
    for _, category := range guestbook.Categories {
        fmt.Printf("ID: %d, Название: %s, Описание: %s\n", 
            category.ID, category.Name, category.Description)
    }
    
    fmt.Println("\n--- СВЯЗИ ЗАПИСЕЙ С КАТЕГОРИЯМИ ---")
    for _, ec := range guestbook.EntryCategories {
        fmt.Printf("ID: %d, ID записи: %d, ID категории: %d\n", 
            ec.ID, ec.EntryID, ec.CategoryID)
    }
}

func findUserByID(guestbook *models.Guestbook, userID int) *models.User {
    for _, user := range guestbook.Users {
        if user.ID == userID {
            return &user
        }
    }
    return nil
}