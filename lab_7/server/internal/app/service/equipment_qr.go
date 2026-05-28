package service

import (
	"bytes"
	"context"
	"fmt"

	"github.com/skip2/go-qrcode"
)

// equipmentInstanceQRURL — URL, закодированный в QR (см. generateAndStoreEquipmentQR).
func (s *Service) equipmentInstanceQRURL(instanceID uint) string {
	base := s.frontendPublicURL
	if base == "" {
		base = "http://localhost:5173"
	}
	return fmt.Sprintf("%s/equipment/instance/%d", base, instanceID)
}

// generateAndStoreEquipmentQR кладёт PNG QR в MinIO; payload — ссылка на карточку экземпляра на фронте.
func (s *Service) generateAndStoreEquipmentQR(ctx context.Context, instanceID uint) (string, error) {
	if s.repo.Storage == nil {
		return "", nil
	}
	png, err := qrcode.Encode(s.equipmentInstanceQRURL(instanceID), qrcode.Highest, 640)
	if err != nil {
		return "", err
	}
	// Отдельно от фото экземпляров (equipment/…), чтобы листинг и выбор файлов были проще.
	key := fmt.Sprintf("qr-codes/instance-%d.png", instanceID)
	if err := s.repo.StorageUpload(ctx, key, bytes.NewReader(png), int64(len(png)), "image/png"); err != nil {
		return "", err
	}
	return key, nil
}
