Write-Host "============================================" -ForegroundColor Cyan
Write-Host "  Suite de Tests - Carritos ULEAM" -ForegroundColor Cyan
Write-Host "  Ejecutando todas las pruebas..." -ForegroundColor Cyan
Write-Host "============================================" -ForegroundColor Cyan
Write-Host ""

Write-Host "[PASO 4] Tests de Repositorio con GORM + SQLite" -ForegroundColor Yellow
Write-Host "------------------------------------------" -ForegroundColor Yellow
go test ./internal/storage/... -cover -v
if ($LASTEXITCODE -ne 0) {
    Write-Host "[ERROR] Fallaron tests de repositorio." -ForegroundColor Red
    exit $LASTEXITCODE
}
Write-Host ""

Write-Host "[PASO 2] Tests de Service con Mock" -ForegroundColor Yellow
Write-Host "------------------------------------------" -ForegroundColor Yellow
go test ./internal/service/... -cover -v
if ($LASTEXITCODE -ne 0) {
    Write-Host "[ERROR] Fallaron tests de service." -ForegroundColor Red
    exit $LASTEXITCODE
}
Write-Host ""

Write-Host "[PASO 3] Tests de Handler con httptest + Fake" -ForegroundColor Yellow
Write-Host "------------------------------------------" -ForegroundColor Yellow
go test ./internal/handlers/... -cover -v
if ($LASTEXITCODE -ne 0) {
    Write-Host "[ERROR] Fallaron tests de handler." -ForegroundColor Red
    exit $LASTEXITCODE
}
Write-Host ""

Write-Host "============================================" -ForegroundColor Cyan
Write-Host "  Cobertura Global" -ForegroundColor Cyan
Write-Host "============================================" -ForegroundColor Cyan
go test ./... -cover -count=1
if ($LASTEXITCODE -ne 0) {
    Write-Host "[ERROR] Fallaron tests globales." -ForegroundColor Red
    exit $LASTEXITCODE
}

Write-Host ""
Write-Host "============================================" -ForegroundColor Green
Write-Host "  TODOS LOS TESTS PASARON EXITOSAMENTE" -ForegroundColor Green
Write-Host "============================================" -ForegroundColor Green
