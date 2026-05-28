package repository

import (
	"context"
	"strings"
	"time"

	"invent-web-app/internal/app/ds"
)

const defaultImgPresignTTL = 15 * time.Minute

// HydrateImgURLs заполняет ImgURL для известных сущностей/срезов сущностей.
// Ожидается, что в Img хранится object key (например "users/1/avatar.png"), а не полный URL.
func (r *Repository) HydrateImgURLs(ctx context.Context, v any) {
	if r == nil || r.Storage == nil || v == nil {
		return
	}

	switch x := v.(type) {
	case *ds.Document:
		x.URL = r.PresignIfKey(ctx, x.ObjectKey)
	case []ds.Document:
		for i := range x {
			x[i].URL = r.PresignIfKey(ctx, x[i].ObjectKey)
		}
	case *ds.User:
		x.ImgURL = r.PresignIfKey(ctx, x.Img)
	case []ds.User:
		for i := range x {
			x[i].ImgURL = r.PresignIfKey(ctx, x[i].Img)
		}
	case *ds.EquipmentCategory:
		x.ImgURL = r.PresignIfKey(ctx, x.Img)
	case []ds.EquipmentCategory:
		for i := range x {
			x[i].ImgURL = r.PresignIfKey(ctx, x[i].Img)
		}
	case *ds.EquipmentModel:
		x.ImgURL = r.PresignIfKey(ctx, x.Img)
		x.Type.ImgURL = r.PresignIfKey(ctx, x.Type.Img)
	case []ds.EquipmentModel:
		for i := range x {
			x[i].ImgURL = r.PresignIfKey(ctx, x[i].Img)
			x[i].Type.ImgURL = r.PresignIfKey(ctx, x[i].Type.Img)
		}
	case *ds.EquipmentInstance:
		x.ImgURL = r.PresignIfKey(ctx, x.Img)
		x.QrImgURL = r.PresignIfKey(ctx, x.QrImg)
		x.Model.ImgURL = r.PresignIfKey(ctx, x.Model.Img)
		x.Model.Type.ImgURL = r.PresignIfKey(ctx, x.Model.Type.Img)
	case []ds.EquipmentInstance:
		for i := range x {
			x[i].ImgURL = r.PresignIfKey(ctx, x[i].Img)
			x[i].QrImgURL = r.PresignIfKey(ctx, x[i].QrImg)
			x[i].Model.ImgURL = r.PresignIfKey(ctx, x[i].Model.Img)
			x[i].Model.Type.ImgURL = r.PresignIfKey(ctx, x[i].Model.Type.Img)
		}
	case *ds.TicketItem:
		// Для файлов в тикете (например, акты) может не быть модели/инстанса, тогда просто пропускаем эти поля.
		x.Model.ImgURL = r.PresignIfKey(ctx, x.Model.Img)
		x.Model.Type.ImgURL = r.PresignIfKey(ctx, x.Model.Type.Img)
		if x.Instance != nil {
			x.Instance.ImgURL = r.PresignIfKey(ctx, x.Instance.Img)
			x.Instance.QrImgURL = r.PresignIfKey(ctx, x.Instance.QrImg)
			x.Instance.Model.ImgURL = r.PresignIfKey(ctx, x.Instance.Model.Img)
			x.Instance.Model.Type.ImgURL = r.PresignIfKey(ctx, x.Instance.Model.Type.Img)
		}
	case []ds.TicketItem:
		for i := range x {
			x[i].Model.ImgURL = r.PresignIfKey(ctx, x[i].Model.Img)
			x[i].Model.Type.ImgURL = r.PresignIfKey(ctx, x[i].Model.Type.Img)
			if x[i].Instance != nil {
				x[i].Instance.ImgURL = r.PresignIfKey(ctx, x[i].Instance.Img)
				x[i].Instance.QrImgURL = r.PresignIfKey(ctx, x[i].Instance.QrImg)
				x[i].Instance.Model.ImgURL = r.PresignIfKey(ctx, x[i].Instance.Model.Img)
				x[i].Instance.Model.Type.ImgURL = r.PresignIfKey(ctx, x[i].Instance.Model.Type.Img)
			}
		}
	case *ds.WriteOff:
		x.AuthorizedBy.ImgURL = r.PresignIfKey(ctx, x.AuthorizedBy.Img)
		x.Model.ImgURL = r.PresignIfKey(ctx, x.Model.Img)
		x.Model.Type.ImgURL = r.PresignIfKey(ctx, x.Model.Type.Img)
		if x.Item != nil {
			x.Item.ImgURL = r.PresignIfKey(ctx, x.Item.Img)
			x.Item.Model.ImgURL = r.PresignIfKey(ctx, x.Item.Model.Img)
			x.Item.Model.Type.ImgURL = r.PresignIfKey(ctx, x.Item.Model.Type.Img)
		}
	case []ds.WriteOff:
		for i := range x {
			x[i].AuthorizedBy.ImgURL = r.PresignIfKey(ctx, x[i].AuthorizedBy.Img)
			x[i].Model.ImgURL = r.PresignIfKey(ctx, x[i].Model.Img)
			x[i].Model.Type.ImgURL = r.PresignIfKey(ctx, x[i].Model.Type.Img)
			if x[i].Item != nil {
				x[i].Item.ImgURL = r.PresignIfKey(ctx, x[i].Item.Img)
				x[i].Item.Model.ImgURL = r.PresignIfKey(ctx, x[i].Item.Model.Img)
				x[i].Item.Model.Type.ImgURL = r.PresignIfKey(ctx, x[i].Item.Model.Type.Img)
			}
		}
	}
}

func (r *Repository) PresignIfKey(ctx context.Context, img string) string {
	img = strings.TrimSpace(img)
	if img == "" {
		return ""
	}
	// Если в БД уже лежит URL (наследие) — не ломаем.
	if strings.HasPrefix(img, "http://") || strings.HasPrefix(img, "https://") {
		return img
	}
	u, err := r.Storage.GetPresignedURL(ctx, img, defaultImgPresignTTL)
	if err != nil {
		return ""
	}
	return u
}
