# Documentación de Tests - Módulo Carritos ULEAM

## Estructura de la Suite de Pruebas

Se implementaron **6 tests** distribuidos en **3 capas** siguiendo el patrón arquitectónico del proyecto:

```
modelo (dominio) → repository (storage) → service → handler
```

---

## Capa 1: Repositorio (Storage) — `internal/storage/repository_test.go`

### Propósito
Validar que el repositorio real con GORM + SQLite persiste y recupera datos correctamente.

### ¿Qué se probó?
- `TestSQLiteAlmacen_CrearYListarCarrito`: Crea un carrito en SQLite `:memory:`, luego lista todos y verifica que los campos coincidan exactamente.
- `TestSQLiteAlmacen_GetCarritoByNumero`: Crea un carrito, lo busca por su número, verifica campos.

### ¿Cómo funciona?
1. Se abre una base de datos SQLite en memoria pura (`:memory:`) usando el driver `github.com/glebarez/sqlite`.
2. Se ejecuta `AutoMigrate` para crear las tablas.
3. Se llama al método `CreateCarrito` del repositorio real.
4. Se llama a `GetAllCarritos` / `GetCarritoByNumero`.
5. Se comparan campo por campo los valores originales vs. obtenidos.

---

## Capa 2: Service (Lógica de Negocio) — `internal/service/chofer_service_test.go`

### Propósito
Probar una regla de negocio real usando un **Mock** del repositorio, sin tocar la base de datos.

### Regla de Negocio
> "No se puede registrar un chofer con una licencia que ya existe en el sistema."

### ¿Qué se probó?
- `TestCrearChofer_LicenciaDuplicada`:
  - Se configura el `MockAlmacen.GetChoferByLicenciaFunc` para que devuelva un chofer existente (simulando duplicado).
  - Se llama a `ChoferService.CrearChofer()`.
  - Se espera que el servicio **rechace** la creación y devuelva un error con el mensaje `"ya existe un chofer con la licencia X"`.
  - Se verifica que `CreateChofer` del repositorio **NUNCA** sea invocado.

- `TestCrearChofer_Exitoso`:
  - Se configura el mock para que `GetChoferByLicencia` devuelva `ErrNotFound` (licencia disponible).
  - Se llama a `CrearChofer()` y se espera que la creación sea exitosa con ID asignado.

### Diagrama del flujo con Mock

```
Test                      ChoferService              MockAlmacen
  │                            │                        │
  │  CrearChofer(chofer)       │                        │
  │───────────────────────────>│                        │
  │                            │  GetChoferByLicencia() │
  │                            │───────────────────────>│
  │                            │  Devuelve Chofer (dup) │
  │                            │<───────────────────────│
  │                            │                        │
  │  Error: licencia duplicada │  (NO llama Create)     │
  │<───────────────────────────│                        │
```

---

## Capa 3: Handler (HTTP) — `internal/handlers/carrito_handler_test.go`

### Propósito
Probar los handlers HTTP usando `net/http/httptest` y un **Fake en memoria** (`MemoriaAlmacen`).

### ¿Qué se probó?
- `TestCarritoCreate_Unauthorized`:
  - Se configura un router chi con `AuthMiddleware`.
  - Se envía POST **sin token** de autenticación.
  - Se verifica que responda con **HTTP 401** y body `{"error":"no autorizado"}`.

- `TestCarritoCreate_Success`:
  - Se envía POST **con token válido** + body JSON válido.
  - Se verifica que responda con **HTTP 201** y que el JSON devuelto contenga `numero_carrito: 999`.

### ¿Qué es el Fake en Memoria?
`MemoriaAlmacen` es una implementación completa de la interface `Almacen` que guarda los datos en **mapas de Go** protegidos con `sync.RWMutex`. No usa GORM ni SQLite. Simula el comportamiento del repositorio real pero funciona completamente en memoria, ideal para tests rápidos.

---

## Resumen de Archivos Creados/Modificados

### Nuevos
| Archivo | Descripción |
|---|---|
| `internal/storage/mock_almacen.go` | Mock para tests (function fields configurables) |
| `internal/storage/memoria.go` | Fake Almacen en memoria (maps + mutex) |
| `internal/service/chofer_service.go` | Service con regla de licencia duplicada |
| `internal/service/chofer_service_test.go` | Tests del service con mock |
| `internal/handlers/carrito_handler_test.go` | Tests de handler con httptest + fake |
| `internal/storage/repository_test.go` | Tests de repositorio real con SQLite :memory: |

### Modificados
| Archivo | Cambio |
|---|---|
| `internal/dominio/chofer.go` | Se agregó `GetChoferByLicencia` a la interface `ChoferRepository` |
| `internal/storage/chofer_sqlite.go` | Implementación SQLite de `GetChoferByLicencia` |
| `internal/middleware/middleware.go` | Se agregó `AuthMiddleware` + constante `FixedToken` |

---

## Cómo Ejecutar los Tests

### Prerrequisitos
- Go 1.26.4 o superior
- Las dependencias instaladas (`go mod tidy` si es necesario)

### Ejecutar todos los tests con cobertura

```bash
go test ./... -cover
```

### Ejecutar tests de un paquete específico

```bash
# Tests del service (Paso 2)
go test ./internal/service/... -cover -v

# Tests del handler (Paso 3)
go test ./internal/handlers/... -cover -v

# Tests del repositorio (Paso 4)
go test ./internal/storage/... -cover -v
```

### Ejecutar script automatizado (recomendado)

```bash
# Windows (PowerShell)
.\ejecutar_tests.ps1

# Windows (CMD)
ejecutar_tests.bat
```

El script ejecuta los tests en orden lógico (repositorio → service → handler), muestra los resultados con formato y colores, y se detiene si algún paso falla.

### Ejecutar un test específico por nombre

```bash
go test ./... -run TestCrearChofer_LicenciaDuplicada -v
go test ./... -run TestCarritoCreate_Unauthorized -v
go test ./... -run TestSQLiteAlmacen_CrearYListarCarrito -v
```

### Ejecutar con formato detallado

```bash
go test ./... -v
```
