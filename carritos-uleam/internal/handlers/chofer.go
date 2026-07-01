package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"uleam-transporte/internal/dominio"
	"uleam-transporte/internal/storage"
)

type ChoferHandler struct {
	almacen storage.Almacen
}

func NewChoferHandler(almacen storage.Almacen) *ChoferHandler {
	return &ChoferHandler{almacen: almacen}
}

func (h *ChoferHandler) List(w http.ResponseWriter, r *http.Request) {
	choferes, err := h.almacen.GetAllChoferes()
	if err != nil {
		RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	RespondJSON(w, http.StatusOK, choferes)
}

func (h *ChoferHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		RespondError(w, http.StatusBadRequest, "id_chofer debe ser un entero")
		return
	}

	chofer, err := h.almacen.GetChoferByID(id)
	if err == storage.ErrNotFound {
		RespondError(w, http.StatusNotFound, "chofer no encontrado")
		return
	}
	if err != nil {
		RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	RespondJSON(w, http.StatusOK, chofer)
}

func (h *ChoferHandler) Create(w http.ResponseWriter, r *http.Request) {
	var chofer dominio.Chofer
	if err := json.NewDecoder(r.Body).Decode(&chofer); err != nil {
		RespondError(w, http.StatusBadRequest, "JSON invalido")
		return
	}

	if err := chofer.Validate(); err != nil {
		RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	creado, err := h.almacen.CreateChofer(chofer)
	if err != nil {
		if err == storage.ErrConflict {
			RespondError(w, http.StatusConflict, "el chofer ya existe")
			return
		}
		RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	RespondJSON(w, http.StatusCreated, creado)
}

func (h *ChoferHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		RespondError(w, http.StatusBadRequest, "id_chofer debe ser un entero")
		return
	}

	var chofer dominio.Chofer
	if err := json.NewDecoder(r.Body).Decode(&chofer); err != nil {
		RespondError(w, http.StatusBadRequest, "JSON invalido")
		return
	}
	chofer.ID = id

	if err := chofer.Validate(); err != nil {
		RespondError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.almacen.UpdateChofer(chofer); err != nil {
		if err == storage.ErrNotFound {
			RespondError(w, http.StatusNotFound, "chofer no encontrado")
			return
		}
		RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	RespondJSON(w, http.StatusOK, chofer)
}

func (h *ChoferHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		RespondError(w, http.StatusBadRequest, "id_chofer debe ser un entero")
		return
	}

	if err := h.almacen.DeleteChofer(id); err != nil {
		if err == storage.ErrNotFound {
			RespondError(w, http.StatusNotFound, "chofer no encontrado")
			return
		}
		RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}