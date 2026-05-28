// Package rest содержит HTTP-обработчики JSON API.
// Это тонкий слой над service: парсинг входа (path/query/body), вызов сервиса,
// формирование ответа через response.* и единое отображение ошибок (см. respond.go).
//
// Файлы разбиты по предметным областям БД (по сущности):
//   - health_rest.go       — HealthCheck
//   - users_rest.go        — пользователи и аутентификация
//   - equipment_rest.go    — экземпляры оборудования (equipment_instances)
//   - models_rest.go       — модели оборудования (equipment_models)
//   - types_rest.go        — категории/типы (equipment_categories)
//   - tickets_rest.go      — заявки (tickets)
//   - ticket_items_rest.go — элементы заявок (ticket_items)
//   - writeoffs_rest.go    — списания (writeoffs)
//   - locations_rest.go    — локации (locations)
//   - activity_rest.go     — журнал действий (activity_logs)
//   - reports_rest.go      — агрегированные отчёты
//   - files_rest.go        — загрузка/presign файлов в MinIO
package rest

import (
	"invent-web-app/internal/app/service"
)

// REST — HTTP-обработчики JSON API.
type REST struct {
	svc *service.Service
}

// New создаёт REST-обработчик поверх сервисного слоя.
func New(s *service.Service) *REST {
	return &REST{svc: s}
}
