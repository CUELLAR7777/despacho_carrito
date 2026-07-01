package storage

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"uleam-transporte/internal/dominio"
)

type SQLiteAlmacen struct {
	db *gorm.DB
}

func NewSQLiteAlmacen(db *gorm.DB) *SQLiteAlmacen {
	return &SQLiteAlmacen{db: db}
}

func (s *SQLiteAlmacen) Migrate() error {
	return s.db.AutoMigrate(
		&dominio.Carrito{},
		&dominio.Horario{},
		&dominio.CarritoHorarioRel{},
		&dominio.Chofer{},
		&dominio.DespachoDiario{},
	)
}

func (s *SQLiteAlmacen) Seed() error {
	if err := seedIfEmpty(s.db, &dominio.Horario{}, func() error {
		horarios := []dominio.Horario{
			{Turno: dominio.TurnoMatutino, HoraInicio: "07:00", HoraFin: "12:00"},
			{Turno: dominio.TurnoVespertino, HoraInicio: "13:00", HoraFin: "18:00"},
		}
		for _, h := range horarios {
			if err := s.db.Create(&h).Error; err != nil {
				return fmt.Errorf("seed horario: %w", err)
			}
		}
		return nil
	}); err != nil {
		return err
	}

	if err := seedIfEmpty(s.db, &dominio.Carrito{}, func() error {
		carritos := []dominio.Carrito{
			{Numero: 101, Estado: dominio.EstadoDisponible, CapacidadPasajeros: 15, Color: "Blanco"},
			{Numero: 102, Estado: dominio.EstadoEnViaje, CapacidadPasajeros: 20, Color: "Amarillo"},
			{Numero: 103, Estado: dominio.EstadoMantenimiento, CapacidadPasajeros: 12, Color: "Azul"},
			{Numero: 104, Estado: dominio.EstadoDisponible, CapacidadPasajeros: 18, Color: "Verde"},
		}
		for _, c := range carritos {
			if err := s.db.Create(&c).Error; err != nil {
				return fmt.Errorf("seed carrito: %w", err)
			}
		}
		return nil
	}); err != nil {
		return err
	}

	if err := seedIfEmpty(s.db, &dominio.Chofer{}, func() error {
		choferes := []dominio.Chofer{
			{Nombre: "Carlos Mena", Licencia: "A123456", Celular: "0991112223", Estado: dominio.EstadoChoferDisponible},
			{Nombre: "Luis Zambrano", Licencia: "B987654", Celular: "0992223334", Estado: dominio.EstadoChoferEnRuta},
			{Nombre: "Ana Vera", Licencia: "C456789", Celular: "0993334445", Estado: dominio.EstadoChoferDescanso},
		}
		for _, c := range choferes {
			if err := s.db.Create(&c).Error; err != nil {
				return fmt.Errorf("seed chofer: %w", err)
			}
		}
		return nil
	}); err != nil {
		return err
	}

	if err := seedIfEmpty(s.db, &dominio.DespachoDiario{}, func() error {
		despachos := []dominio.DespachoDiario{
			{Fecha: "2026-06-22", NumeroCarrito: 101, IDHorario: 1, IDChofer: 1, PasajerosActuales: 12},
			{Fecha: "2026-06-22", NumeroCarrito: 102, IDHorario: 2, IDChofer: 2, PasajerosActuales: 18},
		}
		for _, d := range despachos {
			if err := s.db.Create(&d).Error; err != nil {
				return fmt.Errorf("seed despacho: %w", err)
			}
		}
		return nil
	}); err != nil {
		return err
	}

	if err := seedIfEmpty(s.db, &dominio.CarritoHorarioRel{}, func() error {
		now := time.Now().Format("2006-01-02 15:04:05")
		asignaciones := []dominio.CarritoHorarioRel{
			{NumeroCarrito: 101, IDHorario: 1, HoraAsignacion: now},
			{NumeroCarrito: 102, IDHorario: 1, HoraAsignacion: now},
			{NumeroCarrito: 102, IDHorario: 2, HoraAsignacion: now},
			{NumeroCarrito: 104, IDHorario: 2, HoraAsignacion: now},
		}
		for _, a := range asignaciones {
			if err := s.db.Create(&a).Error; err != nil {
				return fmt.Errorf("seed asignacion: %w", err)
			}
		}
		return nil
	}); err != nil {
		return err
	}

	return nil
}

func seedIfEmpty(db *gorm.DB, model interface{}, seed func() error) error {
	var count int64
	if err := db.Model(model).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	return seed()
}

// ---- CarritoRepository ----

func (s *SQLiteAlmacen) GetAllCarritos() ([]dominio.Carrito, error) {
	var carritos []dominio.Carrito
	if err := s.db.Find(&carritos).Error; err != nil {
		return nil, fmt.Errorf("get all carritos: %w", err)
	}
	if carritos == nil {
		carritos = []dominio.Carrito{}
	}
	return carritos, nil
}

func (s *SQLiteAlmacen) GetCarritoByNumero(numero int) (dominio.Carrito, error) {
	var c dominio.Carrito
	err := s.db.First(&c, numero).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c, ErrNotFound
	}
	if err != nil {
		return c, fmt.Errorf("get carrito: %w", err)
	}
	return c, nil
}

func (s *SQLiteAlmacen) CreateCarrito(c dominio.Carrito) error {
	if err := s.db.Create(&c).Error; err != nil {
		if isConstraintError(err) {
			return ErrConflict
		}
		return fmt.Errorf("create carrito: %w", err)
	}
	return nil
}

func (s *SQLiteAlmacen) UpdateCarrito(c dominio.Carrito) error {
	result := s.db.Save(&c)
	if result.Error != nil {
		return fmt.Errorf("update carrito: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLiteAlmacen) DeleteCarrito(numero int) error {
	result := s.db.Delete(&dominio.Carrito{}, numero)
	if result.Error != nil {
		return fmt.Errorf("delete carrito: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLiteAlmacen) GetHorariosByCarrito(numero int) ([]dominio.CarritoHorario, error) {
	var result []dominio.CarritoHorario
	err := s.db.Raw(`
		SELECT ch.numero_carrito, ch.id_horario, ch.hora_asignacion,
		       h.turno, h.hora_inicio, h.hora_fin
		FROM carrito_horario ch
		JOIN horarios h ON h.id_horario = ch.id_horario
		JOIN carritos c ON c.numero_carrito = ch.numero_carrito AND c.deleted_at IS NULL
		WHERE ch.numero_carrito = ?
		ORDER BY h.turno, h.hora_inicio
	`, numero).Scan(&result).Error
	if err != nil {
		return nil, fmt.Errorf("get horarios by carrito: %w", err)
	}
	if result == nil {
		result = []dominio.CarritoHorario{}
	}
	return result, nil
}

// ---- HorarioRepository ----

func (s *SQLiteAlmacen) GetAllHorarios() ([]dominio.Horario, error) {
	var horarios []dominio.Horario
	if err := s.db.Find(&horarios).Error; err != nil {
		return nil, fmt.Errorf("get all horarios: %w", err)
	}
	if horarios == nil {
		horarios = []dominio.Horario{}
	}
	return horarios, nil
}

func (s *SQLiteAlmacen) GetHorarioByID(id int) (dominio.Horario, error) {
	var h dominio.Horario
	err := s.db.First(&h, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return h, ErrNotFound
	}
	if err != nil {
		return h, fmt.Errorf("get horario: %w", err)
	}
	return h, nil
}

func (s *SQLiteAlmacen) CreateHorario(h dominio.Horario) (dominio.Horario, error) {
	if err := s.db.Create(&h).Error; err != nil {
		return h, fmt.Errorf("create horario: %w", err)
	}
	return h, nil
}

func (s *SQLiteAlmacen) UpdateHorario(h dominio.Horario) error {
	result := s.db.Save(&h)
	if result.Error != nil {
		return fmt.Errorf("update horario: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLiteAlmacen) DeleteHorario(id int) error {
	result := s.db.Delete(&dominio.Horario{}, id)
	if result.Error != nil {
		return fmt.Errorf("delete horario: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLiteAlmacen) GetCarritosByHorario(id int) ([]dominio.CarritoHorario, error) {
	var result []dominio.CarritoHorario
	err := s.db.Raw(`
		SELECT ch.numero_carrito, ch.id_horario, ch.hora_asignacion,
		       c.estado_carrito, c.capacidad_pasajeros, c.color
		FROM carrito_horario ch
		JOIN carritos c ON c.numero_carrito = ch.numero_carrito AND c.deleted_at IS NULL
		WHERE ch.id_horario = ?
		ORDER BY c.numero_carrito
	`, id).Scan(&result).Error
	if err != nil {
		return nil, fmt.Errorf("get carritos by horario: %w", err)
	}
	if result == nil {
		result = []dominio.CarritoHorario{}
	}
	return result, nil
}

// ---- CarritoHorarioRepository ----

func (s *SQLiteAlmacen) AsignarCarritoHorario(rel dominio.CarritoHorarioRel) error {
	if err := s.ensureExists("carrito", rel.NumeroCarrito); err != nil {
		return err
	}
	if err := s.ensureExists("horario", rel.IDHorario); err != nil {
		return err
	}
	rel.HoraAsignacion = time.Now().Format("2006-01-02 15:04:05")
	if err := s.db.Create(&rel).Error; err != nil {
		if isConstraintError(err) {
			return ErrConflict
		}
		return fmt.Errorf("asignar carrito horario: %w", err)
	}
	return nil
}

func (s *SQLiteAlmacen) DesasignarCarritoHorario(rel dominio.CarritoHorarioRel) error {
	result := s.db.Where("numero_carrito = ? AND id_horario = ?", rel.NumeroCarrito, rel.IDHorario).
		Delete(&dominio.CarritoHorarioRel{})
	if result.Error != nil {
		return fmt.Errorf("desasignar carrito horario: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLiteAlmacen) ensureExists(entity string, id int) error {
	var count int64
	switch entity {
	case "carrito":
		s.db.Model(&dominio.Carrito{}).Where("numero_carrito = ?", id).Count(&count)
	case "horario":
		s.db.Model(&dominio.Horario{}).Where("id_horario = ?", id).Count(&count)
	case "chofer":
		s.db.Model(&dominio.Chofer{}).Where("id_chofer = ?", id).Count(&count)
	default:
		return fmt.Errorf("entidad desconocida: %s", entity)
	}
	if count == 0 {
		return fmt.Errorf("%s con id %d no encontrado", entity, id)
	}
	return nil
}

func isConstraintError(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "UNIQUE constraint") || strings.Contains(msg, "PRIMARY KEY")
}
