package request

// Эти структуры используются для биндинга запросов из JSON в Go структуры

// UserCreateRequest — создание учётной записи администратором (POST /api/users).
type UserCreateRequest struct {
	Username string `json:"username" example:"ivanov" binding:"required,min=3,max=100" description:"Имя пользователя (уникальное)"`
	Email    string `json:"email" example:"ivanov@example.com" binding:"required,email" description:"Email (уникальный)"`
	Password string `json:"password" example:"password" binding:"required,min=6" description:"Пароль (минимум 6 символов)"`
	Role     string `json:"role" example:"user" binding:"required,oneof=user laborant inventory_manager admin" description:"Роль пользователя"`
}

type UserAuthRequest struct {
	Login    string `json:"login" example:"ivanov@example.com" binding:"required" description:"Email или username"` // email or username
	Password string `json:"password" example:"password" binding:"required" description:"Пароль"`
}

// UserMePatchRequest — обновление собственного профиля (только для текущего пользователя).
type UserMePatchRequest struct {
	Username        *string `json:"username,omitempty" example:"ivanov" binding:"omitempty,min=3,max=100" description:"Новый username"`
	Email           *string `json:"email,omitempty" example:"ivanov@example.com" binding:"omitempty,email" description:"Новый email"`
	Img             *string `json:"img,omitempty" example:"users/1/photo.png" binding:"omitempty,max=255" description:"Ключ изображения в MinIO"`
	CurrentPassword *string `json:"current_password,omitempty" binding:"omitempty,min=6" description:"Текущий пароль (обязателен при смене пароля)"`
	NewPassword     *string `json:"new_password,omitempty" binding:"omitempty,min=6" description:"Новый пароль"`
}

// UserAdminPatchRequest — правка пользователя администратором.
type UserAdminPatchRequest struct {
	Username *string `json:"username,omitempty" binding:"omitempty,min=3,max=100"`
	Email    *string `json:"email,omitempty" binding:"omitempty,email"`
	Role     *string `json:"role,omitempty" binding:"omitempty,oneof=user laborant inventory_manager admin"`
	Password *string `json:"password,omitempty" binding:"omitempty,min=6"`
	Img      *string `json:"img,omitempty" binding:"omitempty,max=255"`
	IsActive *bool   `json:"is_active,omitempty"`
	Comment  *string `json:"comment,omitempty"`
}

type TicketCreateRequest struct {
	Type        string `json:"type" example:"repair" binding:"required,oneof=repair network hardware software" description:"Тип заявки"`
	Name        string `json:"name" example:"Не включается ПК" binding:"required,max=200" description:"Короткое название/тема"`
	Description string `json:"description" example:"После обновления Windows не стартует." description:"Подробное описание проблемы"`
	Comment     string `json:"comment" example:"Новый комментарий." description:"Комментарий (опционально)"`
}

type TicketUpdateRequest struct {
	Type        string `json:"type" example:"repair" binding:"omitempty,oneof=repair network hardware software" description:"Тип заявки"`
	Name        string `json:"name" example:"Не включается ПК" binding:"omitempty,max=200" description:"Короткое название/тема"`
	Description string `json:"description" example:"Уточнение описания." description:"Подробное описание проблемы"`
	Comment     string `json:"comment" example:"Комментарий." description:"Комментарий (опционально)"`
}

type TicketItemAddRequest struct {
	// Один из двух идентификаторов должен быть передан:
	// - instance_id: для выдачи конкретного экземпляра оборудования
	// - model_id: для расходников (по модели)
	InstanceID *uint  `json:"instance_id,omitempty" example:"1" description:"ID конкретного экземпляра оборудования (если выдаём экземпляр)"`
	ModelID    *uint  `json:"model_id,omitempty" example:"1" description:"ID модели расходника (если выдаём расходник)"`
	Quantity   int    `json:"quantity" example:"1" binding:"omitempty,min=1" description:"Количество (для экземпляра всегда 1)"`
	Comment    string `json:"comment" example:"Новый комментарий." description:"Комментарий к выдаче (опционально)"`
}

type TicketItemUpdateRequest struct {
	Quantity int    `json:"quantity" example:"2" binding:"omitempty,min=1" description:"Количество (для экземпляра всегда 1)"`
	Comment  string `json:"comment" example:"Изменён комментарий." description:"Комментарий (опционально)"`
}

type EquipmentCreateRequest struct {
	ModelID       uint   `json:"model_id" example:"1" binding:"required" description:"ID модели оборудования"`
	LocationID    *uint  `json:"location_id,omitempty" example:"1" description:"ID локации (местоположение); null/omit чтобы не задавать"`
	InventNumber  int    `json:"invent_number" example:"100001" binding:"required,min=1" description:"Инвентарный номер (уникальный)"`
	FactoryNumber string `json:"factory_number" example:"SN-12345" binding:"omitempty,max=255" description:"Заводской номер (необязательно)"`
	Status        string `json:"status" example:"active" binding:"omitempty,oneof=active broken" description:"Статус экземпляра (active или broken)"`
	Name          string `json:"name" example:"ПК-01" binding:"omitempty,max=200" description:"Понятное имя/метка экземпляра"`
	Description   string `json:"description" example:"Системный блок в кабинете 101" description:"Описание экземпляра"`
	Img           string `json:"img" example:"equipment/55/2f7c0c3b.png" description:"Ключ изображения в MinIO (object key)"`
	Comment       string `json:"comment" example:"Новый комментарий." description:"Комментарий (опционально)"`
	IsActive      *bool  `json:"is_active" example:"true" description:"Активность записи (логическое удаление)"`
}

type EquipmentUpdateRequest struct {
	LocationID    *uint   `json:"location_id,omitempty" example:"1" description:"ID локации; передайте 0 чтобы сбросить (сделать null)"`
	FactoryNumber *string `json:"factory_number,omitempty" example:"SN-12345" binding:"omitempty,max=255" description:"Заводской номер (необязательно); пустая строка — сброс"`
	Status        string  `json:"status" example:"broken" binding:"omitempty,oneof=active broken" description:"Статус экземпляра (active или broken)"`
	Name          string  `json:"name" example:"ПК-01" binding:"omitempty,max=200" description:"Понятное имя/метка экземпляра"`
	Description   *string `json:"description" example:"Перенесён на склад" description:"Описание экземпляра"`
	Img           *string `json:"img,omitempty" example:"equipment/55/2f7c0c3b.png" description:"Ключ изображения в MinIO (object key)"`
	Comment       string  `json:"comment" example:"Обновлён комментарий." description:"Комментарий (опционально)"`
	IsActive      *bool   `json:"is_active" example:"true" description:"Активность записи (логическое удаление)"`
}

type TypeCreateRequest struct {
	Name        string `json:"name" example:"Компьютеры" binding:"required,min=1,max=100" description:"Название категории (уникальное)"`
	Description string `json:"description" example:"Стационарные ПК и моноблоки" description:"Описание категории"`
	Img         string `json:"img" example:"types/3/cover.png" description:"Ключ изображения в MinIO (object key)"`
	Comment     string `json:"comment" example:"Описание категории." description:"Комментарий (опционально)"`
	IsActive    *bool  `json:"is_active" example:"true" description:"Активность записи (логическое удаление)"`
}

type TypeUpdateRequest struct {
	Name        string  `json:"name" example:"Компьютеры" binding:"omitempty,min=1,max=100" description:"Название категории (уникальное)"`
	Description *string `json:"description" example:"Обновлённое описание" description:"Описание категории"`
	Img         *string `json:"img" example:"types/3/cover.png" description:"Ключ изображения в MinIO (object key)"`
	Comment     *string `json:"comment" example:"Обновлённое описание." description:"Комментарий (опционально)"`
	IsActive    *bool   `json:"is_active" example:"true" description:"Активность записи (логическое удаление)"`
}

type ModelCreateRequest struct {
	TypeID       uint   `json:"type_id" example:"1" binding:"required" description:"ID категории (типа)"`
	Name         string `json:"name" example:"Dell Optiplex 7050" binding:"required,min=1,max=200" description:"Название модели"`
	Description  string `json:"description" example:"Intel i5, 8GB RAM" description:"Описание модели"`
	IsConsumable bool   `json:"is_consumable" example:"false" description:"true если это расходник"`
	Count        int    `json:"count" example:"0" binding:"omitempty,min=0" description:"Только для расходника: остаток на складе. Для нерасходника не передавать (или 0), считается по экземплярам"`
	Img          string `json:"img" example:"models/10/cover.png" description:"Ключ изображения в MinIO (object key)"`
	Comment      string `json:"comment" example:"Комментарий." description:"Комментарий (опционально)"`
	IsActive     *bool  `json:"is_active" example:"true" description:"Активность записи (логическое удаление)"`
}

type ModelUpdateRequest struct {
	TypeID       *uint   `json:"type_id" example:"1" description:"ID категории (типа)"`
	Name         *string `json:"name" example:"Dell Optiplex 7050" description:"Название модели"`
	Description  *string `json:"description" example:"Intel i5, 8GB RAM" description:"Описание модели"`
	IsConsumable *bool   `json:"is_consumable" example:"false" description:"true если это расходник"`
	Count        *int    `json:"count" example:"10" binding:"omitempty,min=0" description:"Количество на складе (только для расходников)"`
	Img          *string `json:"img" example:"models/10/cover.png" description:"Ключ изображения в MinIO (object key)"`
	Comment      *string `json:"comment" example:"Комментарий." description:"Комментарий (опционально)"`
	IsActive     *bool   `json:"is_active" example:"true" description:"Активность записи (логическое удаление)"`
}

type LocationCreateRequest struct {
	Name        string `json:"name" example:"Кабинет 101" binding:"required,min=1,max=200" description:"Название локации (уникальное)"`
	Description string `json:"description" example:"Первый этаж, левое крыло" description:"Описание локации"`
	Comment     string `json:"comment" example:"Примечание" description:"Комментарий (опционально)"`
	IsActive    *bool  `json:"is_active" example:"true" description:"Активность записи (логическое удаление)"`
}

type LocationUpdateRequest struct {
	Name        *string `json:"name" example:"Кабинет 101" description:"Название локации (уникальное)"`
	Description *string `json:"description" example:"Обновлено" description:"Описание локации"`
	Comment     *string `json:"comment" example:"Примечание" description:"Комментарий (опционально)"`
	IsActive    *bool   `json:"is_active" example:"true" description:"Активность записи (логическое удаление)"`
}

type WriteOffCreateRequest struct {
	// Один из вариантов:
	// - item_id: списание конкретного экземпляра
	// - model_id + quantity: списание расходника по модели
	ItemID    *uint  `json:"item_id,omitempty" example:"1" description:"ID экземпляра оборудования для списания (если списываем экземпляр)"`
	ModelID   *uint  `json:"model_id,omitempty" example:"1" description:"ID модели расходника (если списываем расходник); при списании экземпляра можно не передавать"`
	Quantity  int    `json:"quantity" example:"1" binding:"omitempty,min=1" description:"Количество (для экземпляра всегда 1)"`
	Name      string `json:"name" example:"Акт списания" binding:"required,min=1,max=200" description:"Название акта"`
	Reason    string `json:"reason" example:"Не подлежит ремонту" description:"Причина списания"`
	ActNumber string `json:"act_number" example:"ACT-2026-0001" binding:"required,min=1,max=128" description:"Номер акта (уникальный)"`
	Comment   string `json:"comment" example:"Комментарий" description:"Комментарий (опционально)"`
}

type DocumentAttachRequest struct {
	// DocumentID — привязать уже загруженный документ платформы (вместо новой загрузки).
	DocumentID  *uint  `json:"document_id,omitempty" example:"5" description:"ID документа на платформе для привязки"`
	ObjectKey   string `json:"object_key" example:"docs/10/act.pdf" binding:"omitempty,min=1,max=512" description:"Ключ файла в MinIO (object key)"`
	Filename    string `json:"filename" example:"акт.pdf" binding:"omitempty,min=1,max=255" description:"Имя файла (как показано пользователю)"`
	ContentType string `json:"content_type" example:"application/pdf" binding:"omitempty,min=1,max=128" description:"MIME тип"`
	Size        int64  `json:"size" example:"123456" binding:"omitempty,min=0" description:"Размер файла в байтах"`
	IsPublic    *bool  `json:"is_public,omitempty" example:"false" description:"Сделать документ публичным (видимым обычным пользователям)"`
	Comment     string `json:"comment" example:"Скан акта" description:"Комментарий (опционально)"`
}

type DocumentLinkRequest struct {
	DocumentID uint `json:"document_id" example:"5" binding:"required" description:"ID документа на платформе"`
}

type DocumentAccessUpdateRequest struct {
	IsPublic *bool `json:"is_public,omitempty" example:"true" description:"Сделать документ публичным/приватным"`
}
