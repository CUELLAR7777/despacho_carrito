# Módulo 1: Gestión de Transporte Interno ULEAM

API REST para gestión de carritos, horarios, choferes y despachos diarios del transporte interno de la Universidad Laica Eloy Alfaro de Manabí (ULEAM).

## Arquitectura: Hexagonal (Puertos y Adaptadores)

```
                   ┌──────────────────┐
                   │   Handlers HTTP   │  ← Capa de entrada (HTTP)
                   │   (chi router)    │
                   └────────┬─────────┘
                            │ depende de
                   ┌────────▼─────────┐
                   │    Almacen       │  ← Puerto (interfaz en storage/)
                   │   (interface)    │
                   └────────┬─────────┘
                            │ implementa
                   ┌────────▼─────────┐
                   │   SQLiteAlmacen  │  ← Adaptador concreto
                   │   (gorm + sqlite)│
                   └────────┬─────────┘
                            │
                   ┌────────▼─────────┐
                   │    SQLite DB      │
                   │  (archivo.db)     │
                   └──────────────────┘
```

### Capas

1. **Dominio** (`internal/dominio/`): Entidades (Carrito, Horario, Chofer, DespachoDiario) + puertos (interfaces repository). No importa infraestructura.

2. **Almacenamiento** (`internal/storage/`): Interfaz `Almacen` y adaptador `SQLiteAlmacen` con **GORM** (ORM) sobre SQLite.

3. **Handlers HTTP** (`internal/handlers/`): Reciben `Almacen` por inyección de dependencias. Traducen HTTP ↔ JSON ↔ storage.

4. **Middleware** (`internal/middleware/`): Configuración CORS.

5. **Main** (`cmd/api/main.go`): Wiring, GORM AutoMigrate, seed, servidor HTTP.

---

## Patrones de Diseño

### 1. Inversión de Dependencias (DIP)
Los handlers dependen de la **interfaz** `storage.Almacen`, no de la implementación concreta:
```go
type CarritoHandler struct {
    almacen storage.Almacen
}
```

### 2. Inyección de Dependencias
```go
almacen := initGORM(*dbPath)
srv := handlers.NewServer(almacen)
```

### 3. Repository
Cada entidad tiene su interfaz repository en `dominio/` e implementación en `storage/`.

### 4. Composite Interface
`Almacen` compone los 5 repositorios:
```go
type Almacen interface {
    dominio.CarritoRepository
    dominio.HorarioRepository
    dominio.CarritoHorarioRepository
    dominio.ChoferRepository
    dominio.DespachoDiarioRepository
}
```

---

## Estructura de Archivos

```
F:\Universidad\chamba\carritos-uleam\
├── Explicacion.md                    ← Este archivo
├── go.mod                            ← Dependencias (gorm, glebarez/sqlite, chi)
├── go.sum
├── api.exe                           ← Binario compilado (Windows)
├── cmd/
│   └── api/
│       └── main.go                   ← Entry point, GORM init, migraciones, seed
└── internal/
    ├── dominio/
    │   ├── carrito.go                ← Carrito + EstadoCarrito + CarritoRepository
    │   ├── chofer.go                 ← Chofer + EstadoChofer + ChoferRepository
    │   ├── horario.go                ← Horario + Turno + CarritoHorarioRel + HorarioRepository
    │   └── despacho_diario.go        ← DespachoDiario + DespachoDiarioRepository
    ├── storage/
    │   ├── almacen.go                ← Interfaz Almacen + errores compartidos
    │   ├── sqlite.go                 ← GORM AutoMigrate, Seed, Carrito/Horario CRUD
    │   ├── chofer_sqlite.go          ← Chofer CRUD con GORM
    │   └── despacho_diario_sqlite.go ← DespachoDiario CRUD con GORM
    ├── handlers/
    │   ├── respond.go                ← RespondJSON / RespondError
    │   ├── carrito.go                ← CRUD Carrito + asignación horarios
    │   ├── chofer.go                 ← CRUD Chofer
    │   ├── horario.go                ← CRUD Horario
    │   ├── despacho_diario.go        ← CRUD DespachoDiario
    │   └── server.go                 ← Router Chi con rutas /api/v1
    └── middleware/
        └── middleware.go             ← CORS
```

---

## Modelo de Datos (DER)

```
┌─────────────┐       ┌──────────────────┐       ┌──────────────┐
│   carritos  │       │ carrito_horario  │       │   horarios   │
├─────────────┤       ├──────────────────┤       ├──────────────┤
│ PK numero   │──1:N──│ FK numero (CASC) │──N:1──│ PK id (AUTO) │
│ estado      │       │ FK id     (CASC) │       │ turno        │
│ capacidad   │       │ hora_asignacion  │       │ hora_inicio  │
│ color       │       └──────────────────┘       │ hora_fin     │
│ deleted_at  │                                   └──────────────┘
└──────┬──────┘
       │ 1:N
       │
┌──────▼──────────┐       ┌──────────────┐
│ despachos_diarios│       │   choferes   │
├─────────────────┤       ├──────────────┤
│ PK id (AUTO)    │──N:1──│ PK id (AUTO) │
│ fecha            │       │ nombre       │
│ FK numero (CASC)│       │ licencia     │
│ FK id_hor (CASC)│       │ celular      │
│ FK id_chof(CASC)│       │ estado       │
│ pasajeros_actuales│     └──────────────┘
└─────────────────┘
```

- **Carrito** ↔ **Horario**: relación N:M vía `carrito_horario` con `ON DELETE CASCADE`
- **Carrito** → **DespachoDiario**: 1:N (un carrito tiene muchos despachos)
- **Horario** → **DespachoDiario**: 1:N
- **Chofer** → **DespachoDiario**: 1:N
- Soft delete en `carritos` (columna `deleted_at`, GORM lo maneja automáticamente)

---

## Auto-migraciones con GORM

GORM `AutoMigrate()` crea/actualiza las tablas automáticamente al iniciar el servidor:

```go
func (s *SQLiteAlmacen) Migrate() error {
    return s.db.AutoMigrate(
        &dominio.Carrito{},
        &dominio.Horario{},
        &dominio.CarritoHorarioRel{},
        &dominio.Chofer{},
        &dominio.DespachoDiario{},
    )
}
```

No se necesita escribir DDL manualmente. GORM también maneja:
- **Soft delete** automático para Carrito (via `gorm.DeletedAt`)
- **Foreign keys** con `ON DELETE CASCADE`
- **Constraints** `NOT NULL`, `DEFAULT`, `CHECK` via struct tags

---

## Seed Data

Al iniciar, si la BD está vacía se insertan datos de ejemplo:

- **Horarios**: Matutino (07:00-12:00), Vespertino (13:00-18:00)
- **Carritos**: 101 (Blanco), 102 (Amarillo), 103 (Azul), 104 (Verde)
- **Choferes**: Carlos Mena, Luis Zambrano, Ana Vera
- **Despachos**: 2 despachos de ejemplo
- **Asignaciones**: carritos ↔ horarios (varias combinaciones)

---

## Dependencias

| Dependencia | Versión | Propósito |
|------------|---------|-----------|
| `gorm.io/gorm` | v1.31+ | ORM para Go (AutoMigrate, CRUD, soft delete) |
| `github.com/glebarez/sqlite` | v1.11+ | Driver SQLite puro Go (sin CGO) para GORM |
| `github.com/go-chi/chi/v5` | v5.3.0 | Router HTTP composable |
| `github.com/go-chi/cors` | v1.2.2 | Middleware CORS |

---

## API Reference Completa

Todas las rutas bajo `http://localhost:8080/api/v1/...`

### Carritos (`/carritos`)

| Método | Ruta | Descripción | Códigos |
|--------|------|-------------|---------|
| GET | `/carritos` | Listar todos | 200 |
| POST | `/carritos` | Crear uno | 201, 400, 409 |
| GET | `/carritos/{numero}` | Obtener por número | 200, 404 |
| PUT | `/carritos/{numero}` | Actualizar | 200, 400, 404 |
| DELETE | `/carritos/{numero}` | Eliminar (soft) | 204, 404 |
| GET | `/carritos/{numero}/horarios` | Horarios asignados | 200, 404 |
| POST | `/carritos/{numero}/horarios` | Asignar horario | 201, 404, 409 |
| DELETE | `/carritos/{numero}/horarios/{idH}` | Desasignar horario | 204, 404 |

### Horarios (`/horarios`)

| Método | Ruta | Descripción | Códigos |
|--------|------|-------------|---------|
| GET | `/horarios` | Listar todos | 200 |
| POST | `/horarios` | Crear uno | 201, 400 |
| GET | `/horarios/{id}` | Obtener por ID | 200, 404 |
| PUT | `/horarios/{id}` | Actualizar | 200, 400, 404 |
| DELETE | `/horarios/{id}` | Eliminar | 204, 404 |
| GET | `/horarios/{id}/carritos` | Carritos asignados | 200, 404 |

### Choferes (`/choferes`)

| Método | Ruta | Descripción | Códigos |
|--------|------|-------------|---------|
| GET | `/choferes` | Listar todos | 200 |
| POST | `/choferes` | Crear uno | 201, 400, 409 |
| GET | `/choferes/{id}` | Obtener por ID | 200, 404 |
| PUT | `/choferes/{id}` | Actualizar | 200, 400, 404 |
| DELETE | `/choferes/{id}` | Eliminar | 204, 404 |

### Despachos Diarios (`/despachos-diarios`)

| Método | Ruta | Descripción | Códigos |
|--------|------|-------------|---------|
| GET | `/despachos-diarios` | Listar todos | 200 |
| POST | `/despachos-diarios` | Crear uno | 201, 400 |
| GET | `/despachos-diarios/{id}` | Obtener por ID | 200, 404 |
| PUT | `/despachos-diarios/{id}` | Actualizar | 200, 400, 404 |
| DELETE | `/despachos-diarios/{id}` | Eliminar | 204, 404 |

---

## Tests para Postman

A continuación, ejemplos listos para importar en Postman o probar manualmente. En todos los casos la URL base es `http://localhost:8080/api/v1`.

### Configuración inicial
1. Abre Postman
2. Crea una nueva Colección llamada "Transporte ULEAM"
3. Para las requests que usan JSON, configura el Header:
   - `Content-Type: application/json`
4. Ejecuta el servidor: `.\api.exe`

---

### 1. Listar carritos (seed)
```
GET http://localhost:8080/api/v1/carritos
```
Sin body. Sin headers especiales.

Respuesta esperada: `200 OK`
```json
[
  {"numero_carrito":101,"estado_carrito":"Disponible","capacidad_pasajeros":15,"color":"Blanco","deleted_at":null},
  {"numero_carrito":102,"estado_carrito":"En Viaje","capacidad_pasajeros":20,"color":"Amarillo","deleted_at":null},
  {"numero_carrito":103,"estado_carrito":"Mantenimiento","capacidad_pasajeros":12,"color":"Azul","deleted_at":null},
  {"numero_carrito":104,"estado_carrito":"Disponible","capacidad_pasajeros":18,"color":"Verde","deleted_at":null}
]
```

---

### 2. Crear carrito
```
POST http://localhost:8080/api/v1/carritos
Content-Type: application/json
```
Body (JSON):
```json
{
  "numero_carrito": 200,
  "estado_carrito": "Disponible",
  "capacidad_pasajeros": 25,
  "color": "Rojo"
}
```

Respuesta esperada: `201 Created`

---

### 3. Error: carrito duplicado (409)
```
POST http://localhost:8080/api/v1/carritos
Content-Type: application/json
```
Body (JSON):
```json
{
  "numero_carrito": 101,
  "estado_carrito": "Disponible",
  "capacidad_pasajeros": 10,
  "color": "Negro"
}
```

Respuesta esperada: `409 Conflict`
```json
{"error":"el carrito ya existe"}
```

---

### 4. Obtener carrito por número
```
GET http://localhost:8080/api/v1/carritos/101
```
Sin body.

Respuesta esperada: `200 OK`

---

### 5. Error: carrito no encontrado (404)
```
GET http://localhost:8080/api/v1/carritos/999
```
Sin body.

Respuesta esperada: `404 Not Found`
```json
{"error":"carrito no encontrado"}
```

---

### 6. Actualizar carrito
```
PUT http://localhost:8080/api/v1/carritos/200
Content-Type: application/json
```
Body (JSON):
```json
{
  "estado_carrito": "Mantenimiento",
  "capacidad_pasajeros": 25,
  "color": "Rojo"
}
```

Respuesta esperada: `200 OK`

---

### 7. Eliminar carrito (soft delete)
```
DELETE http://localhost:8080/api/v1/carritos/200
```
Sin body.

Respuesta esperada: `204 No Content`

---

### 8. Verificar soft delete (404)
```
GET http://localhost:8080/api/v1/carritos/200
```
Sin body.

Respuesta esperada: `404 Not Found`
```json
{"error":"carrito no encontrado"}
```

---

### 9. Listar horarios (seed)
```
GET http://localhost:8080/api/v1/horarios
```
Sin body.

Respuesta esperada: `200 OK`
```json
[
  {"id_horario":1,"turno":"Matutina","hora_inicio":"07:00","hora_fin":"12:00"},
  {"id_horario":2,"turno":"Vespertina","hora_inicio":"13:00","hora_fin":"18:00"}
]
```

---

### 10. Crear horario
```
POST http://localhost:8080/api/v1/horarios
Content-Type: application/json
```
Body (JSON):
```json
{
  "turno": "Vespertina",
  "hora_inicio": "14:00",
  "hora_fin": "19:00"
}
```

Respuesta esperada: `201 Created`
```json
{"id_horario":3,"turno":"Vespertina","hora_inicio":"14:00","hora_fin":"19:00"}
```

---

### 11. Asignar horario a carrito
```
POST http://localhost:8080/api/v1/carritos/101/horarios
Content-Type: application/json
```
Body (JSON):
```json
{
  "id_horario": 2
}
```

Respuesta esperada: `201 Created`
```json
{"numero_carrito":101,"id_horario":2}
```

---

### 12. Ver horarios de un carrito
```
GET http://localhost:8080/api/v1/carritos/101/horarios
```
Sin body.

Respuesta esperada: `200 OK`
```json
[
  {
    "numero_carrito": 101,
    "id_horario": 1,
    "hora_asignacion": "2026-06-22 13:30:34",
    "turno": "Matutina",
    "hora_inicio": "07:00",
    "hora_fin": "12:00"
  }
]
```

---

### 13. Desasignar horario de carrito
```
DELETE http://localhost:8080/api/v1/carritos/101/horarios/2
```
Sin body.

Respuesta esperada: `204 No Content`

---

### 14. Ver carritos de un horario
```
GET http://localhost:8080/api/v1/horarios/1/carritos
```
Sin body.

Respuesta esperada: `200 OK`
```json
[
  {
    "numero_carrito": 101,
    "id_horario": 1,
    "hora_asignacion": "2026-06-22 13:30:34",
    "estado_carrito": "Disponible",
    "capacidad_pasajeros": 15,
    "color": "Blanco"
  }
]
```

---

### 15. Listar choferes (seed)
```
GET http://localhost:8080/api/v1/choferes
```
Sin body.

Respuesta esperada: `200 OK`
```json
[
  {"id_chofer":1,"nombre_chofer":"Carlos Mena","licencia":"A123456","celular":"0991112223","estado_chofer":"Disponible"},
  {"id_chofer":2,"nombre_chofer":"Luis Zambrano","licencia":"B987654","celular":"0992223334","estado_chofer":"En Ruta"},
  {"id_chofer":3,"nombre_chofer":"Ana Vera","licencia":"C456789","celular":"0993334445","estado_chofer":"Descanso"}
]
```

---

### 16. Crear chofer
```
POST http://localhost:8080/api/v1/choferes
Content-Type: application/json
```
Body (JSON):
```json
{
  "nombre_chofer": "Pedro Gomez",
  "licencia": "D555888",
  "celular": "0995556667",
  "estado_chofer": "Disponible"
}
```

Respuesta esperada: `201 Created`
```json
{"id_chofer":4,"nombre_chofer":"Pedro Gomez","licencia":"D555888","celular":"0995556667","estado_chofer":"Disponible"}
```

---

### 17. Listar despachos diarios (seed)
```
GET http://localhost:8080/api/v1/despachos-diarios
```
Sin body.

Respuesta esperada: `200 OK`
```json
[
  {"id_despacho":1,"fecha":"2026-06-22","numero_carrito":101,"id_horario":1,"id_chofer":1,"pasajeros_actuales":12},
  {"id_despacho":2,"fecha":"2026-06-22","numero_carrito":102,"id_horario":2,"id_chofer":2,"pasajeros_actuales":18}
]
```

---

### 18. Crear despacho diario
```
POST http://localhost:8080/api/v1/despachos-diarios
Content-Type: application/json
```
Body (JSON):
```json
{
  "fecha": "2026-06-22",
  "numero_carrito": 101,
  "id_horario": 1,
  "id_chofer": 1,
  "pasajeros_actuales": 15
}
```

Respuesta esperada: `201 Created`

---

### 19. Error: FK carrito no existe
```
POST http://localhost:8080/api/v1/despachos-diarios
Content-Type: application/json
```
Body (JSON):
```json
{
  "fecha": "2026-06-22",
  "numero_carrito": 999,
  "id_horario": 1,
  "id_chofer": 1,
  "pasajeros_actuales": 5
}
```

Respuesta esperada: `400 Bad Request`
```json
{"error":"carrito con id 999 no encontrado"}
```

---

### 20. Error: validación (400)
```
POST http://localhost:8080/api/v1/carritos
Content-Type: application/json
```
Body (JSON):
```json
{
  "numero_carrito": 0,
  "estado_carrito": "Invalido",
  "capacidad_pasajeros": 0,
  "color": ""
}
```

Respuesta esperada: `400 Bad Request`
```json
{"error":"numero_carrito debe ser un entero positivo"}
```

---

## Cómo usar el binario compilado

### Opción 1: Ejecutar `api.exe` directamente
```bash
.\api.exe
```
Esto inicia el servidor en `http://localhost:8080` usando `./data/transporte.db`.

### Opción 2: Puerto personalizado
```bash
.\api.exe --addr=:3000 --db=./data/mi-base.db
```

### Opción 3: Usando Go (código fuente)
```bash
go run ./cmd/api/
go run ./cmd/api/ --addr=:3000
```

---

## Inicio Rápido

```bash
# 1. Compilar
go build -o api.exe ./cmd/api/

# 2. Ejecutar
.\api.exe

# 3. Probar
curl http://localhost:8080/api/v1/carritos
```
