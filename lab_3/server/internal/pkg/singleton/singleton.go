package singleton

import "invent-web-app/internal/app/ds"

// В продакшене здесь будет извлечение из JWT/сессии
func GetCurrentActor() *ds.User {
	return &ds.User{
		ID:       1,
		Username: "user1",
		Email:    "user1@isit.ru",
		Role:     "user", // user/laborant/admin
	}
}

func IsModerator() bool {
	user := GetCurrentActor()
	return user.Role == "laborant" || user.Role == "admin"
}

func IsCreator(ticket *ds.Ticket) bool {
	return GetCurrentActor().ID == ticket.AuthorID
}
