# Hito 3 · Agrega a Neon las canchas y los eventos del catálogo
# (internal/datos/catalogo.go): 8 canchas en Manta, Portoviejo, Jaramijó y
# Montecristi y 18 eventos de los cinco deportes, con fechas desde mañana.
#
# Pide la cadena de conexión del DUEÑO (neondb_owner) sin mostrarla y corre
# "go run . -catalogo" en servidor/. No cambia tablas, usuarios, claves ni
# permisos, y no hay que tocar nada en Render: la API publicada los muestra
# apenas termina. Se puede repetir: usa ids fijos (101 en adelante) y no
# duplica ni borra nada.
#
# Uso, desde la raíz del repositorio (Bypass vale solo para este proceso):
#   powershell -NoProfile -ExecutionPolicy Bypass -File .\servidor\scripts\catalogo-neon.ps1
$ErrorActionPreference = "Stop"
$servidor = Split-Path $PSScriptRoot -Parent

if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    $env:Path = "C:\Program Files\Go\bin;" + $env:Path
}

function Read-Oculto($pregunta) {
    $seguro = Read-Host $pregunta -AsSecureString
    return ([System.Net.NetworkCredential]::new("", $seguro).Password).Trim()
}

while ($true) {
    $texto = Read-Oculto "Pegue la cadena de Neon del DUENO (neondb_owner); no se mostrara"
    $uri = $null
    if (-not ([Uri]::TryCreate($texto, [UriKind]::Absolute, [ref]$uri) -and $uri.Scheme -in @("postgres", "postgresql") -and $uri.Host -ne "")) {
        Write-Host "Eso no es una cadena postgresql:// (copiela de Neon, boton Connect). Otra vez:" -ForegroundColor Yellow
        continue
    }
    if ($uri.UserInfo.Split(":")[0] -in @("eventosports_api", "pagos_cola", "pagos_app")) {
        Write-Host "Esa es la cadena de un servicio. Aqui va la del dueno de las tablas (neondb_owner). Otra vez:" -ForegroundColor Yellow
        continue
    }
    break
}
# Conexión directa: el host sin "-pooler".
$env:MIGRACION_DATABASE_URL = "postgresql://" + $uri.UserInfo + "@" + $uri.Host.Replace("-pooler", "") + $uri.AbsolutePath + $uri.Query
try {
    Push-Location $servidor
    try {
        go run . -catalogo
        if ($LASTEXITCODE -ne 0) { throw "El catalogo fallo: revise el mensaje de arriba." }
    }
    finally { Pop-Location }
}
finally {
    Remove-Item Env:MIGRACION_DATABASE_URL -ErrorAction SilentlyContinue
}
Write-Host ""
Write-Host "Listo: abra https://eventosports-web.onrender.com para ver los eventos."
