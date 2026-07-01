package storage

import (
	"uleam-transporte/internal/dominio"
)

type MockAlmacen struct {
	GetAllCarritosFunc           func() ([]dominio.Carrito, error)
	GetCarritoByNumeroFunc       func(numero int) (dominio.Carrito, error)
	CreateCarritoFunc            func(c dominio.Carrito) error
	UpdateCarritoFunc            func(c dominio.Carrito) error
	DeleteCarritoFunc            func(numero int) error
	GetHorariosByCarritoFunc     func(numero int) ([]dominio.CarritoHorario, error)
	GetAllHorariosFunc           func() ([]dominio.Horario, error)
	GetHorarioByIDFunc           func(id int) (dominio.Horario, error)
	CreateHorarioFunc            func(h dominio.Horario) (dominio.Horario, error)
	UpdateHorarioFunc            func(h dominio.Horario) error
	DeleteHorarioFunc            func(id int) error
	GetCarritosByHorarioFunc     func(id int) ([]dominio.CarritoHorario, error)
	AsignarCarritoHorarioFunc    func(rel dominio.CarritoHorarioRel) error
	DesasignarCarritoHorarioFunc func(rel dominio.CarritoHorarioRel) error
	GetAllChoferesFunc           func() ([]dominio.Chofer, error)
	GetChoferByIDFunc            func(id int) (dominio.Chofer, error)
	GetChoferByLicenciaFunc      func(licencia string) (dominio.Chofer, error)
	CreateChoferFunc             func(c dominio.Chofer) (dominio.Chofer, error)
	UpdateChoferFunc             func(c dominio.Chofer) error
	DeleteChoferFunc             func(id int) error
	GetAllDespachosFunc          func() ([]dominio.DespachoDiario, error)
	GetDespachoByIDFunc          func(id int) (dominio.DespachoDiario, error)
	CreateDespachoFunc           func(d dominio.DespachoDiario) (dominio.DespachoDiario, error)
	UpdateDespachoFunc           func(d dominio.DespachoDiario) error
	DeleteDespachoFunc           func(id int) error
}

func (m *MockAlmacen) GetAllCarritos() ([]dominio.Carrito, error) {
	if m.GetAllCarritosFunc != nil {
		return m.GetAllCarritosFunc()
	}
	return []dominio.Carrito{}, nil
}

func (m *MockAlmacen) GetCarritoByNumero(numero int) (dominio.Carrito, error) {
	if m.GetCarritoByNumeroFunc != nil {
		return m.GetCarritoByNumeroFunc(numero)
	}
	return dominio.Carrito{}, ErrNotFound
}

func (m *MockAlmacen) CreateCarrito(c dominio.Carrito) error {
	if m.CreateCarritoFunc != nil {
		return m.CreateCarritoFunc(c)
	}
	return nil
}

func (m *MockAlmacen) UpdateCarrito(c dominio.Carrito) error {
	if m.UpdateCarritoFunc != nil {
		return m.UpdateCarritoFunc(c)
	}
	return nil
}

func (m *MockAlmacen) DeleteCarrito(numero int) error {
	if m.DeleteCarritoFunc != nil {
		return m.DeleteCarritoFunc(numero)
	}
	return nil
}

func (m *MockAlmacen) GetHorariosByCarrito(numero int) ([]dominio.CarritoHorario, error) {
	if m.GetHorariosByCarritoFunc != nil {
		return m.GetHorariosByCarritoFunc(numero)
	}
	return []dominio.CarritoHorario{}, nil
}

func (m *MockAlmacen) GetAllHorarios() ([]dominio.Horario, error) {
	if m.GetAllHorariosFunc != nil {
		return m.GetAllHorariosFunc()
	}
	return []dominio.Horario{}, nil
}

func (m *MockAlmacen) GetHorarioByID(id int) (dominio.Horario, error) {
	if m.GetHorarioByIDFunc != nil {
		return m.GetHorarioByIDFunc(id)
	}
	return dominio.Horario{}, ErrNotFound
}

func (m *MockAlmacen) CreateHorario(h dominio.Horario) (dominio.Horario, error) {
	if m.CreateHorarioFunc != nil {
		return m.CreateHorarioFunc(h)
	}
	return h, nil
}

func (m *MockAlmacen) UpdateHorario(h dominio.Horario) error {
	if m.UpdateHorarioFunc != nil {
		return m.UpdateHorarioFunc(h)
	}
	return nil
}

func (m *MockAlmacen) DeleteHorario(id int) error {
	if m.DeleteHorarioFunc != nil {
		return m.DeleteHorarioFunc(id)
	}
	return nil
}

func (m *MockAlmacen) GetCarritosByHorario(id int) ([]dominio.CarritoHorario, error) {
	if m.GetCarritosByHorarioFunc != nil {
		return m.GetCarritosByHorarioFunc(id)
	}
	return []dominio.CarritoHorario{}, nil
}

func (m *MockAlmacen) AsignarCarritoHorario(rel dominio.CarritoHorarioRel) error {
	if m.AsignarCarritoHorarioFunc != nil {
		return m.AsignarCarritoHorarioFunc(rel)
	}
	return nil
}

func (m *MockAlmacen) DesasignarCarritoHorario(rel dominio.CarritoHorarioRel) error {
	if m.DesasignarCarritoHorarioFunc != nil {
		return m.DesasignarCarritoHorarioFunc(rel)
	}
	return nil
}

func (m *MockAlmacen) GetAllChoferes() ([]dominio.Chofer, error) {
	if m.GetAllChoferesFunc != nil {
		return m.GetAllChoferesFunc()
	}
	return []dominio.Chofer{}, nil
}

func (m *MockAlmacen) GetChoferByID(id int) (dominio.Chofer, error) {
	if m.GetChoferByIDFunc != nil {
		return m.GetChoferByIDFunc(id)
	}
	return dominio.Chofer{}, ErrNotFound
}

func (m *MockAlmacen) GetChoferByLicencia(licencia string) (dominio.Chofer, error) {
	if m.GetChoferByLicenciaFunc != nil {
		return m.GetChoferByLicenciaFunc(licencia)
	}
	return dominio.Chofer{}, ErrNotFound
}

func (m *MockAlmacen) CreateChofer(c dominio.Chofer) (dominio.Chofer, error) {
	if m.CreateChoferFunc != nil {
		return m.CreateChoferFunc(c)
	}
	return c, nil
}

func (m *MockAlmacen) UpdateChofer(c dominio.Chofer) error {
	if m.UpdateChoferFunc != nil {
		return m.UpdateChoferFunc(c)
	}
	return nil
}

func (m *MockAlmacen) DeleteChofer(id int) error {
	if m.DeleteChoferFunc != nil {
		return m.DeleteChoferFunc(id)
	}
	return nil
}

func (m *MockAlmacen) GetAllDespachos() ([]dominio.DespachoDiario, error) {
	if m.GetAllDespachosFunc != nil {
		return m.GetAllDespachosFunc()
	}
	return []dominio.DespachoDiario{}, nil
}

func (m *MockAlmacen) GetDespachoByID(id int) (dominio.DespachoDiario, error) {
	if m.GetDespachoByIDFunc != nil {
		return m.GetDespachoByIDFunc(id)
	}
	return dominio.DespachoDiario{}, ErrNotFound
}

func (m *MockAlmacen) CreateDespacho(d dominio.DespachoDiario) (dominio.DespachoDiario, error) {
	if m.CreateDespachoFunc != nil {
		return m.CreateDespachoFunc(d)
	}
	return d, nil
}

func (m *MockAlmacen) UpdateDespacho(d dominio.DespachoDiario) error {
	if m.UpdateDespachoFunc != nil {
		return m.UpdateDespachoFunc(d)
	}
	return nil
}

func (m *MockAlmacen) DeleteDespacho(id int) error {
	if m.DeleteDespachoFunc != nil {
		return m.DeleteDespachoFunc(id)
	}
	return nil
}
