package datacache

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"
)

const prefix = "data:"

// KeyTypesList — список активных категорий.
func KeyTypesList() string { return prefix + "types:list:active" }

// KeyTypeID — одна категория (для точечной инвалидации).
func KeyTypeID(id uint) string { return fmt.Sprintf("%stypes:id:%d", prefix, id) }

// KeyLocationsList — список активных локаций.
func KeyLocationsList() string { return prefix + "locations:list:active" }

// KeyLocationID — одна локация.
func KeyLocationID(id uint) string { return fmt.Sprintf("%slocations:id:%d", prefix, id) }

// KeyModelsList строит ключ списка моделей по query-параметрам.
func KeyModelsList(typeID, consumable string) string {
	return prefix + "models:list:" + hashQuery(map[string]string{
		"type_id":    strings.TrimSpace(typeID),
		"consumable": strings.TrimSpace(consumable),
	})
}

// KeyEquipmentList — список экземпляров с учётом фильтров и include_inactive.
func KeyEquipmentList(status, category, locationID, search, includeInactive string) string {
	return prefix + "equipment:list:" + hashQuery(map[string]string{
		"status":           strings.TrimSpace(status),
		"category":         strings.TrimSpace(category),
		"location_id":      strings.TrimSpace(locationID),
		"search":           strings.TrimSpace(search),
		"include_inactive": strings.TrimSpace(includeInactive),
	})
}

// KeyReportEquipmentStatus — агрегированный отчёт по статусам.
func KeyReportEquipmentStatus() string { return prefix + "report:equipment-status" }

// Patterns для массовой инвалидации (Redis SCAN).
func PatternTypes() string     { return prefix + "types:*" }
func PatternLocations() string { return prefix + "locations:*" }
func PatternModels() string    { return prefix + "models:*" }
func PatternEquipment() string { return prefix + "equipment:*" }
func PatternReports() string   { return prefix + "report:*" }

func hashQuery(parts map[string]string) string {
	keys := make([]string, 0, len(parts))
	for k := range parts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for i, k := range keys {
		if i > 0 {
			b.WriteByte('|')
		}
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(parts[k])
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:8])
}
