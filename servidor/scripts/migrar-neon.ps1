# Hito 3 · Fase 0 · Prepara la base de Neon desde esta PC.
#
# Pide la cadena de conexión del DUEÑO (neondb_owner) sin mostrarla en
# pantalla, inventa una clave nueva al azar para eventosports_api y corre
# "go run . -migrar" con DEMO_SEED=true: crea o actualiza las tablas,
# siembra ana, eva y luis, y deja a eventosports_api con sus permisos
# justos y esa clave nueva. Al final copia al portapapeles la DATABASE_URL
# de eventosports_api, para pegarla en Render.
#
# Ninguna clave se escribe en pantalla, en un archivo ni en el historial.
# Uso, desde la raíz del repositorio (Bypass vale solo para este proceso):
#   powershell -NoProfile -ExecutionPolicy Bypass -File .\servidor\scripts\migrar-neon.ps1
# Se puede correr las veces que haga falta: no borra nada. Para volver a
# migrar sin tocar Render (por ejemplo, cuando el código trae tablas nuevas),
# pegue también la DATABASE_URL que hoy tiene Render: se conserva su clave.
# Si presiona Enter, eventosports_api recibe una clave nueva y hay que
# actualizarla en Render.
$ErrorActionPreference = "Stop"
$servidor = Split-Path $PSScriptRoot -Parent

# Si Go se instaló con esta terminal abierta, todavía no está en su PATH.
if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    $env:Path = "C:\Program Files\Go\bin;" + $env:Path
}

$seguro = Read-Host "Pegue la cadena de Neon del DUENO (neondb_owner); no se mostrara" -AsSecureString
$cadena = ([System.Net.NetworkCredential]::new("", $seguro).Password).Trim()
if ($cadena -eq "") { throw "No se pego ninguna cadena." }

$uri = [Uri]$cadena
$usuarioDueno = $uri.UserInfo.Split(":")[0]
if ($uri.Scheme -notin @("postgres", "postgresql") -or $uri.Host -eq "") {
    throw "La cadena debe empezar con postgresql:// (copiela de Neon, boton Connect)."
}
if ($usuarioDueno -eq "eventosports_api") {
    throw "Esa es la cadena de la API. Aqui va la del dueno de las tablas (neondb_owner)."
}
# Para migrar se usa la conexion directa: el host sin "-pooler".
$hostDirecto = $uri.Host.Replace("-pooler", "")
$dueno = $cadena.Replace($uri.Host, $hostDirecto)

# Clave de eventosports_api: la que ya tiene Render, si la pega, o una nueva
# de 32 caracteres al azar. La migracion se la pone al rol con ALTER ROLE
# (internal/datos/permisos.go).
$seguroAPI = Read-Host "Pegue la DATABASE_URL que hoy tiene Render (eventosports_api) para conservar su clave, o Enter para crear una nueva; no se mostrara" -AsSecureString
$actual = ([System.Net.NetworkCredential]::new("", $seguroAPI).Password).Trim()
$claveNueva = ($actual -eq "")
if ($claveNueva) {
    $bytes = New-Object byte[] 16
    $rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
    $rng.GetBytes($bytes)
    $rng.Dispose()
    $claveAPI = ([BitConverter]::ToString($bytes)).Replace("-", "").ToLowerInvariant()
}
else {
    $uriAPI = [Uri]$actual
    $partes = $uriAPI.UserInfo.Split(":", 2)
    if ($partes[0] -ne "eventosports_api" -or $partes.Count -lt 2 -or $partes[1] -eq "") {
        throw "Esa no es la DATABASE_URL de eventosports_api con su clave (copiela de Render, Environment)."
    }
    $claveAPI = [Uri]::UnescapeDataString($partes[1])
}
$api = "postgresql://eventosports_api:" + $claveAPI + "@" + $hostDirecto + $uri.AbsolutePath + $uri.Query

Write-Host "Migrando en $hostDirecto, base $($uri.AbsolutePath.TrimStart('/')), con el dueno $usuarioDueno..."
$env:MIGRACION_DATABASE_URL = $dueno
$env:DATABASE_URL = $api
$env:DEMO_SEED = "true"
# La migracion no usa el secreto de los tokens, pero la configuracion lo
# exige; este vive solo mientras corre el script.
if (-not $env:JWT_SECRET) {
    $env:JWT_SECRET = [Guid]::NewGuid().ToString("N") + [Guid]::NewGuid().ToString("N")
    $quitarSecreto = $true
}
Push-Location $servidor
try {
    go run . -migrar
    if ($LASTEXITCODE -ne 0) { throw "La migracion fallo: revise el mensaje de arriba." }
}
finally {
    Pop-Location
    Remove-Item Env:MIGRACION_DATABASE_URL, Env:DATABASE_URL, Env:DEMO_SEED -ErrorAction SilentlyContinue
    if ($quitarSecreto) { Remove-Item Env:JWT_SECRET -ErrorAction SilentlyContinue }
}

Write-Host ""
if ($claveNueva) {
    Set-Clipboard -Value $api
    Write-Host "Listo. La DATABASE_URL de eventosports_api (con su clave nueva) quedo en el portapapeles."
    Write-Host "Peguela en Render, variable DATABASE_URL. No la guarde en ningun archivo del repositorio."
}
else {
    Write-Host "Listo. eventosports_api conserva su clave: Render no necesita cambios."
}
