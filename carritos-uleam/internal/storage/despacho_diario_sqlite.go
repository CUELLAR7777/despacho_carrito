package storage

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	"uleam-transporte/internal/dominio"
)

func (s *SQLiteAlmacen) GetAllDespachos() ([]dominio.DespachoDiario, error) {
	var despachos []dominio.DespachoDiario
	if err := s.db.Find(&despachos).Error; err != nil {
		return nil, fmt.Errorf("get all despachos: %w", err)
	}
	if despachos == nil {
		despachos = []dominio.DespachoDiario{}
	}
	return despachos, nil
}

func (s *SQLiteAlmacen) GetDespachoByID(id int) (dominio.DespachoDiario, error) {
	var d dominio.DespachoDiario
	err := s.db.First(&d, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return d, ErrNotFound
	}
	if err != nil {
		return d, fmt.Errorf("get despacho: %w", err)
	}
	return d, nil
}

func (s *SQLiteAlmacen) CreateDespacho(d dominio.DespachoDiario) (dominio.DespachoDiario, error) {
	if err := s.ensureExists("carrito", d.NumeroCarrito); err != nil {
		return d, err
	}
	if err := s.ensureExists("horario", d.IDHorario); err != nil {
		return d, err
	}
	if err := s.ensureExists("chofer", d.IDChofer); err != nil {
		return d, err
	}
	if err := s.db.Create(&d).Error; err != nil {
		return d, fmt.Errorf("create despacho: %w", err)
	}
	return d, nil
}

func (s *SQLiteAlmacen) UpdateDespacho(d dominio.DespachoDiario) error {
	result := s.db.Save(&d)
	if result.Error != nil {
		return fmt.Errorf("update despacho: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLiteAlmacen) DeleteDespacho(id int) error {
	result := s.db.Delete(&dominio.DespachoDiario{}, id)
	if result.Error != nil {
		return fmt.Errorf("delete despacho: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
