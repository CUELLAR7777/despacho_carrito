@echo off
title Tests - Carritos ULEAM

echo ============================================
echo   Suite de Tests - Carritos ULEAM
echo   Ejecutando todas las pruebas...
echo ============================================
echo.

echo [PASO 4] Tests de Repositorio con GORM + SQLite
echo ------------------------------------------
go test ./internal/storage/... -cover -v
if errorlevel 1 (
    echo [ERROR] Fallaron tests de repositorio.
    pause
    exit /b 1
)
echo.

echo [PASO 2] Tests de Service con Mock
echo ------------------------------------------
go test ./internal/service/... -cover -v
if errorlevel 1 (
    echo [ERROR] Fallaron tests de service.
    pause
    exit /b 1
)
echo.

echo [PASO 3] Tests de Handler con httptest + Fake
echo ------------------------------------------
go test ./internal/handlers/... -cover -v
if errorlevel 1 (
    echo [ERROR] Fallaron tests de handler.
    pause
    exit /b 1
)
echo.

echo ============================================
echo   Cobertura Global
echo ============================================
go test ./... -cover -count=1
if errorlevel 1 (
    echo [ERROR] Fallaron tests globales.
    pause
    exit /b 1
)

echo.
echo ============================================
echo   TODOS LOS TESTS PASARON EXITOSAMENTE
echo ============================================
echo.
pause
