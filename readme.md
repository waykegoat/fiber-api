API Endpoints:
Пользователи:
GET /api/users - все пользователи

GET /api/users/:id - пользователь по ID

POST /api/users - создать пользователя

PUT /api/users/:id - обновить пользователя

DELETE /api/users/:id - удалить пользователя

Записи:
GET /api/entries - все записи

GET /api/entries/:id - запись по ID

POST /api/entries - создать запись

PUT /api/entries/:id - обновить запись

DELETE /api/entries/:id - удалить запись

Категории:
GET /api/categories - все категории

GET /api/categories/:id - категория по ID

POST /api/categories - создать категорию

PUT /api/categories/:id - обновить категорию

DELETE /api/categories/:id - удалить категорию

Связи:
POST /api/entries/:entryId/categories/:categoryId - назначить категорию записи

DELETE /api/entries/:entryId/categories/:categoryId - удалить связь

GET /api/entries/:entryId/categories - категории записи

Дополнительно:
GET /api/stats - статистика

GET /api/search/entries?q=текст - поиск по записям

API полностью соответствует функционалу вашего консольного приложения!

