package repository

// ПРИМЕЧАНИЕ: Эти скрипт используются в основном для Swagger (swaggo) генерации схем.
// Обработчики могут по-прежнему использовать анонимные структуры для биндинга; однако именованные типы
// улучшают отображение (поля/примеры) в Swagger UI без изменения поведения приложения.

type UserRegisterRequest struct {
	Username string `json:"username" example:"ivanov" binding:"required,min=3,max=100"`
	Email    string `json:"email" example:"ivanov@example.com" binding:"required,email"`
	Password string `json:"password" example:"secret123" binding:"required,min=6"`
	Role     string `json:"role" example:"user" binding:"required,oneof=user laborant inventory_manager admin"`
}

type UserAuthRequest struct {
	Login    string `json:"login" example:"ivanov@example.com" binding:"required"` // email or username
	Password string `json:"password" example:"secret123" binding:"required"`
}

type TicketCreateRequest struct {
	Type        string `json:"type" example:"repair" binding:"required,oneof=repair network hardware software"`
	Name        string `json:"name" example:"Не включается ПК" binding:"required,max=200"`
	Description string `json:"description" example:"После обновления Windows не стартует."`
	Comment     string `json:"comment" example:"Новый комментарий."`
}

type TicketUpdateRequest struct {
	Type        string `json:"type" example:"repair" binding:"omitempty,oneof=repair network hardware software"`
	Name        string `json:"name" example:"Не включается ПК" binding:"omitempty,max=200"`
	Description string `json:"description" example:"Уточнение описания."`
	Comment     string `json:"comment" example:"Комментарий."`
}

type TicketItemAddRequest struct {
	// Один из двух идентификаторов должен быть передан:
	// - instance_id: для выдачи конкретного экземпляра оборудования
	// - model_id: для расходников (по модели)
	InstanceID *uint  `json:"instance_id,omitempty" example:"1"`
	ModelID    *uint  `json:"model_id,omitempty" example:"1"`
	Quantity   int    `json:"quantity" example:"1" binding:"omitempty,min=1"`
	Comment    string `json:"comment" example:"Новый комментарий."`
}

type TicketItemUpdateRequest struct {
	Quantity int    `json:"quantity" example:"2" binding:"omitempty,min=1"`
	Comment  string `json:"comment" example:"Изменён комментарий."`
}

type EquipmentCreateRequest struct {
	ModelID  uint   `json:"model_id" example:"1" binding:"required"`
	Status   string `json:"status" example:"available" binding:"omitempty,oneof=available in_use maintenance written_off"`
	Name     string `json:"name" example:"Название оборудования"`
	Img      string `json:"img" example:"/static/img/pc.png"`
	Comment  string `json:"comment" example:"Новый комментарий."`
	IsActive *bool  `json:"is_active" example:"true"`
}

type EquipmentUpdateRequest struct {
	Status   string `json:"status" example:"maintenance" binding:"omitempty,oneof=available in_use maintenance written_off"`
	Name     string `json:"name" example:"ПК-01" binding:"omitempty,max=200"`
	Img      string `json:"img" example:"/static/img/pc.png"`
	Comment  string `json:"comment" example:"Обновлён комментарий."`
	IsActive *bool  `json:"is_active" example:"true"`
}
