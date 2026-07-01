package storage

import (
	"fmt"
	"sync"
	"time"

	"gorm.io/gorm"

	"uleam-transporte/internal/dominio"
)

type MemoriaAlmacen struct {
	mu             sync.RWMutex
	carritos       map[int]dominio.Carrito
	horarios       map[int]dominio.Horario
	relCH          map[string]dominio.CarritoHorarioRel
	choferes       map[int]dominio.Chofer
	despachos      map[int]dominio.DespachoDiario
	nextChoferID   int
	nextHorarioID  int
	nextDespachoID int
}

func NewMemoriaAlmacen() *MemoriaAlmacen {
	return &MemoriaAlmacen{
		carritos:       make(map[int]dominio.Carrito),
		horarios:       make(map[int]dominio.Horario),
		relCH:          make(map[string]dominio.CarritoHorarioRel),
		choferes:       make(map[int]dominio.Chofer),
		despachos:      make(map[int]dominio.DespachoDiario),
		nextChoferID:   1,
		nextHorarioID:  1,
		nextDespachoID: 1,
	}
}

func relKey(numeroCarrito, idHorario int) string {
	return fmt.Sprintf("%d:%d", numeroCarrito, idHorario)
}

func (m *MemoriaAlmacen) GetAllCarritos() ([]dominio.Carrito, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]dominio.Carrito, 0, len(m.carritos))
	for _, c := range m.carritos {
		if !c.DeletedAt.Valid {
			result = append(result, c)
		}
	}
	return result, nil
}

func (m *MemoriaAlmacen) GetCarritoByNumero(numero int) (dominio.Carrito, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	c, ok := m.carritos[numero]
	if !ok || c.DeletedAt.Valid {
		return dominio.Carrito{}, ErrNotFound
	}
	return c, nil
}

func (m *MemoriaAlmacen) CreateCarrito(c dominio.Carrito) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.carritos[c.Numero]; ok {
		return ErrConflict
	}
	m.carritos[c.Numero] = c
	return nil
}

func (m *MemoriaAlmacen) UpdateCarrito(c dominio.Carrito) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.carritos[c.Numero]
	if !ok {
		return ErrNotFound
	}
	m.carritos[c.Numero] = c
	return nil
}

func (m *MemoriaAlmacen) DeleteCarrito(numero int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.carritos[numero]
	if !ok {
		return ErrNotFound
	}
	c.DeletedAt = gorm.DeletedAt{Time: time.Now(), Valid: true}
	m.carritos[numero] = c
	return nil
}

func (m *MemoriaAlmacen) GetHorariosByCarrito(numero int) ([]dominio.CarritoHorario, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if _, ok := m.carritos[numero]; !ok {
		return nil, ErrNotFound
	}
	var result []dominio.CarritoHorario
	for _, rel := range m.relCH {
		if rel.NumeroCarrito == numero {
			h, ok := m.horarios[rel.IDHorario]
			if !ok {
				continue
			}
			result = append(result, dominio.CarritoHorario{
				NumeroCarrito:  rel.NumeroCarrito,
				IDHorario:      rel.IDHorario,
				HoraAsignacion: rel.HoraAsignacion,
				Turno:          string(h.Turno),
				HoraInicio:     h.HoraInicio,
				HoraFin:        h.HoraFin,
			})
		}
	}
	if result == nil {
		result = []dominio.CarritoHorario{}
	}
	return result, nil
}

func (m *MemoriaAlmacen) GetAllHorarios() ([]dominio.Horario, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]dominio.Horario, 0, len(m.horarios))
	for _, h := range m.horarios {
		result = append(result, h)
	}
	return result, nil
}

func (m *MemoriaAlmacen) GetHorarioByID(id int) (dominio.Horario, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	h, ok := m.horarios[id]
	if !ok {
		return dominio.Horario{}, ErrNotFound
	}
	return h, nil
}

func (m *MemoriaAlmacen) CreateHorario(h dominio.Horario) (dominio.Horario, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	h.ID = m.nextHorarioID
	m.nextHorarioID++
	m.horarios[h.ID] = h
	return h, nil
}

func (m *MemoriaAlmacen) UpdateHorario(h dominio.Horario) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.horarios[h.ID]; !ok {
		return ErrNotFound
	}
	m.horarios[h.ID] = h
	return nil
}

func (m *MemoriaAlmacen) DeleteHorario(id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.horarios[id]; !ok {
		return ErrNotFound
	}
	delete(m.horarios, id)
	return nil
}

func (m *MemoriaAlmacen) GetCarritosByHorario(id int) ([]dominio.CarritoHorario, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if _, ok := m.horarios[id]; !ok {
		return nil, ErrNotFound
	}
	var result []dominio.CarritoHorario
	for _, rel := range m.relCH {
		if rel.IDHorario == id {
			c, ok := m.carritos[rel.NumeroCarrito]
			if !ok || c.DeletedAt.Valid {
				continue
			}
			result = append(result, dominio.CarritoHorario{
				NumeroCarrito:      rel.NumeroCarrito,
				IDHorario:          rel.IDHorario,
				HoraAsignacion:     rel.HoraAsignacion,
				EstadoCarrito:      string(c.Estado),
				CapacidadPasajeros: c.CapacidadPasajeros,
				Color:              c.Color,
			})
		}
	}
	if result == nil {
		result = []dominio.CarritoHorario{}
	}
	return result, nil
}

func (m *MemoriaAlmacen) AsignarCarritoHorario(rel dominio.CarritoHorarioRel) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.carritos[rel.NumeroCarrito]; !ok {
		return fmt.Errorf("carrito con id %d no encontrado", rel.NumeroCarrito)
	}
	if _, ok := m.horarios[rel.IDHorario]; !ok {
		return fmt.Errorf("horario con id %d no encontrado", rel.IDHorario)
	}
	key := relKey(rel.NumeroCarrito, rel.IDHorario)
	if _, ok := m.relCH[key]; ok {
		return ErrConflict
	}
	rel.HoraAsignacion = time.Now().Format("2006-01-02 15:04:05")
	m.relCH[key] = rel
	return nil
}

func (m *MemoriaAlmacen) DesasignarCarritoHorario(rel dominio.CarritoHorarioRel) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := relKey(rel.NumeroCarrito, rel.IDHorario)
	if _, ok := m.relCH[key]; !ok {
		return ErrNotFound
	}
	delete(m.relCH, key)
	return nil
}

func (m *MemoriaAlmacen) GetAllChoferes() ([]dominio.Chofer, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]dominio.Chofer, 0, len(m.choferes))
	for _, c := range m.choferes {
		result = append(result, c)
	}
	return result, nil
}

func (m *MemoriaAlmacen) GetChoferByID(id int) (dominio.Chofer, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	c, ok := m.choferes[id]
	if !ok {
		return dominio.Chofer{}, ErrNotFound
	}
	return c, nil
}

func (m *MemoriaAlmacen) GetChoferByLicencia(licencia string) (dominio.Chofer, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, c := range m.choferes {
		if c.Licencia == licencia {
			return c, nil
		}
	}
	return dominio.Chofer{}, ErrNotFound
}

func (m *MemoriaAlmacen) CreateChofer(c dominio.Chofer) (dominio.Chofer, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, existing := range m.choferes {
		if existing.Licencia == c.Licencia {
			return dominio.Chofer{}, ErrConflict
		}
	}
	c.ID = m.nextChoferID
	m.nextChoferID++
	m.choferes[c.ID] = c
	return c, nil
}

func (m *MemoriaAlmacen) UpdateChofer(c dominio.Chofer) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.choferes[c.ID]; !ok {
		return ErrNotFound
	}
	m.choferes[c.ID] = c
	return nil
}

func (m *MemoriaAlmacen) DeleteChofer(id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.choferes[id]; !ok {
		return ErrNotFound
	}
	delete(m.choferes, id)
	return nil
}

func (m *MemoriaAlmacen) GetAllDespachos() ([]dominio.DespachoDiario, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]dominio.DespachoDiario, 0, len(m.despachos))
	for _, d := range m.despachos {
		result = append(result, d)
	}
	return result, nil
}

func (m *MemoriaAlmacen) GetDespachoByID(id int) (dominio.DespachoDiario, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	d, ok := m.despachos[id]
	if !ok {
		return dominio.DespachoDiario{}, ErrNotFound
	}
	return d, nil
}

func (m *MemoriaAlmacen) CreateDespacho(d dominio.DespachoDiario) (dominio.DespachoDiario, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.carritos[d.NumeroCarrito]; !ok {
		return dominio.DespachoDiario{}, fmt.Errorf("carrito con id %d no encontrado", d.NumeroCarrito)
	}
	if _, ok := m.horarios[d.IDHorario]; !ok {
		return dominio.DespachoDiario{}, fmt.Errorf("horario con id %d no encontrado", d.IDHorario)
	}
	if _, ok := m.choferes[d.IDChofer]; !ok {
		return dominio.DespachoDiario{}, fmt.Errorf("chofer con id %d no encontrado", d.IDChofer)
	}
	d.ID = m.nextDespachoID
	m.nextDespachoID++
	m.despachos[d.ID] = d
	return d, nil
}

func (m *MemoriaAlmacen) UpdateDespacho(d dominio.DespachoDiario) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.despachos[d.ID]; !ok {
		return ErrNotFound
	}
	m.despachos[d.ID] = d
	return nil
}

func (m *MemoriaAlmacen) DeleteDespacho(id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.despachos[id]; !ok {
		return ErrNotFound
	}
	delete(m.despachos, id)
	return nil
}
