package service

import (
	"context"
	"fmt"

	"invent-web-app/internal/app/apperr"
	"invent-web-app/internal/app/ds"
	"invent-web-app/internal/app/repository"
	"invent-web-app/internal/pkg/qrlabelpdf"

	"github.com/skip2/go-qrcode"
)

func (s *Service) equipmentQRPNG(instanceID uint) ([]byte, error) {
	return qrcode.Encode(s.equipmentInstanceQRURL(instanceID), qrcode.Highest, 320)
}

func instanceToLabelData(inst *ds.EquipmentInstance, qrPNG []byte) qrlabelpdf.LabelData {
	return qrlabelpdf.LabelData{
		InventNumber:  inst.InventNumber,
		FactoryNumber: inst.FactoryNumber,
		QRPNG:         qrPNG,
	}
}

// EquipmentQRLabelPDF — этикетка 50×40 мм для печати одного экземпляра.
func (s *Service) EquipmentQRLabelPDF(ctx context.Context, c *Caller, id uint) ([]byte, error) {
	inst, err := s.EquipmentGet(ctx, c, id)
	if err != nil {
		return nil, err
	}
	qrPNG, err := s.equipmentQRPNG(inst.ID)
	if err != nil {
		return nil, err
	}
	return qrlabelpdf.SingleLabelPDF(instanceToLabelData(inst, qrPNG))
}

// ModelQRLabelsPDF — лист A4 с сеткой этикеток всех активных экземпляров модели.
func (s *Service) ModelQRLabelsPDF(ctx context.Context, c *Caller, modelID uint) ([]byte, error) {
	if c == nil || c.ID == 0 {
		return nil, apperr.Unauthorized("Не аутентифицирован")
	}
	model, err := s.repo.ModelGetActivePreloadType(ctx, modelID)
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, apperr.NotFound("MODEL_NOT_FOUND", "Модель не найдена", "id")
		}
		return nil, err
	}
	if model.Is_Consumable {
		return nil, apperr.BadRequest("MODEL_IS_CONSUMABLE", "У расходной модели нет экземпляров с QR", "id")
	}
	instances, err := s.repo.EquipmentListActiveByModel(ctx, modelID)
	if err != nil {
		return nil, err
	}
	if len(instances) == 0 {
		return nil, apperr.NotFound("NO_INSTANCES", "У модели нет активных экземпляров", "id")
	}

	labels := make([]qrlabelpdf.LabelData, 0, len(instances))
	for i := range instances {
		qrPNG, err := s.equipmentQRPNG(instances[i].ID)
		if err != nil {
			return nil, err
		}
		labels = append(labels, instanceToLabelData(&instances[i], qrPNG))
	}
	title := fmt.Sprintf("QR: %s", model.Name)
	return qrlabelpdf.GridLabelsPDF(title, labels)
}
