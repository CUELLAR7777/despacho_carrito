package storage

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	"uleam-transporte/internal/dominio"
)

func (s *SQLiteAlmacen) GetAllChoferes() ([]dominio.Chofer, error) {
	var choferes []dominio.Chofer
	if err := s.db.Find(&choferes).Error; err != nil {
		return nil, fmt.Errorf("get all choferes: %w", err)
	}
	if choferes == nil {
		choferes = []dominio.Chofer{}
	}
	return choferes, nil
}

func (s *SQLiteAlmacen) GetChoferByLicencia(licencia string) (dominio.Chofer, error) {
	var c dominio.Chofer
	err := s.db.Where("licencia = ?", licencia).First(&c).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c, ErrNotFound
	}
	if err != nil {
		return c, fmt.Errorf("get chofer by licencia: %w", err)
	}
	return c, nil
}

func (s *SQLiteAlmacen) GetChoferByID(id int) (dominio.Chofer, error) {
	var c dominio.Chofer
	err := s.db.First(&c, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c, ErrNotFound
	}
	if err != nil {
		return c, fmt.Errorf("get chofer: %w", err)
	}
	return c, nil
}

func (s *SQLiteAlmacen) CreateChofer(c dominio.Chofer) (dominio.Chofer, error) {
	if err := s.db.Create(&c).Error; err != nil {
		if isConstraintError(err) {
			return c, ErrConflict
		}
		return c, fmt.Errorf("create chofer: %w", err)
	}
	return c, nil
}

func (s *SQLiteAlmacen) UpdateChofer(c dominio.Chofer) error {
	result := s.db.Save(&c)
	if result.Error != nil {
		return fmt.Errorf("update chofer: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLiteAlmacen) DeleteChofer(id int) error {
	result := s.db.Delete(&dominio.Chofer{}, id)
	if result.Error != nil {
		return fmt.Errorf("delete chofer: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
