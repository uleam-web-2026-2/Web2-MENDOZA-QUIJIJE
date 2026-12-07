# Hito 3 · Prepara las bases de Neon desde esta PC: la de la API (neondb) y
# la de pagos (pagos), en el mismo proyecto.
#
# Pide la cadena de conexión del DUEÑO (neondb_owner) sin mostrarla en
# pantalla y, para cada usuario, la URL que hoy tiene Render (para conservar
# su clave) o Enter para inventar una clave nueva al azar:
#   - eventosports_api: la API (Render, servicio eventosports, DATABASE_URL)
#   - pagos_cola: pagos entra a la cola de la API (servicio de pagos, COLA_URL)
#   - pagos_app: pagos en su base (servicio de pagos, DATABASE_URL)
# Después corre "go run . -migrar" en servidor/ (tablas, ejemplos con
# DEMO_SEED=true, la cola y los permisos de eventosports_api y pagos_cola) y
# en pagos/ (cobros, cupones y los permisos de pagos_app). Al final copia al
# portapapeles, una por una, las URL con clave nueva, para pegarlas en Render.
#
# Ninguna clave se escribe en pantalla, en un archivo ni en el historial.
# Uso (Bypass vale solo para este proceso):
#   powershell -NoProfile -ExecutionPolicy Bypass -File .\servidor\scripts\migrar-neon.ps1
# Se puede correr las veces que haga falta: no borra nada.
$ErrorActionPreference = "Stop"
$servidor = Split-Path $PSScriptRoot -Parent
$pagos = Join-Path (Split-Path $servidor -Parent) "pagos"

# Si Go se instaló con esta terminal abierta, todavía no está en su PATH.
if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    $env:Path = "C:\Program Files\Go\bin;" + $env:Path
}

function Read-Oculto($pregunta) {
    $seguro = Read-Host $pregunta -AsSecureString
    return ([System.Net.NetworkCredential]::new("", $seguro).Password).Trim()
}

function New-ClaveAzar {
    # 32 caracteres hexadecimales al azar: sin símbolos que haya que escapar.
    $bytes = New-Object byte[] 16
    $rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
    $rng.GetBytes($bytes)
    $rng.Dispose()
    return ([BitConverter]::ToString($bytes)).Replace("-", "").ToLowerInvariant()
}

# Si lo pegado no sirve, el script vuelve a preguntar en lugar de terminar:
# si terminara, es facil pegar la cadena en la consola, donde se ve y queda en
# el historial de PowerShell.
function Get-UriPostgres($texto) {
    $u = $null
    if ([Uri]::TryCreate($texto, [UriKind]::Absolute, [ref]$u) -and $u.Scheme -in @("postgres", "postgresql") -and $u.Host -ne "") {
        return $u
    }
    return $null
}

# Devuelve la clave del usuario: la de la URL pegada, o una nueva con Enter.
function Get-ClaveUsuario($usuario, $donde) {
    while ($true) {
        $pegada = Read-Oculto "Pegue la URL de $usuario que hoy tiene Render ($donde) para conservar su clave, o Enter para crear una nueva; no se mostrara"
        if ($pegada -eq "") {
            return @{ Nueva = $true; Clave = (New-ClaveAzar) }
        }
        $u = Get-UriPostgres $pegada
        if ($u) {
            $partes = $u.UserInfo.Split(":", 2)
            if ($partes[0] -eq $usuario -and $partes.Count -eq 2 -and $partes[1] -ne "") {
                return @{ Nueva = $false; Clave = [Uri]::UnescapeDataString($partes[1]) }
            }
        }
        Write-Host "Esa no es una URL de $usuario con su clave (copiela de Render, Environment). Otra vez:" -ForegroundColor Yellow
    }
}

while ($true) {
    $uri = Get-UriPostgres (Read-Oculto "Pegue la cadena de Neon del DUENO (neondb_owner); no se mostrara")
    if (-not $uri) {
        Write-Host "Eso no es una cadena postgresql:// (copiela de Neon, boton Connect). Otra vez:" -ForegroundColor Yellow
        continue
    }
    $usuarioDueno = $uri.UserInfo.Split(":")[0]
    if ($usuarioDueno -in @("eventosports_api", "pagos_cola", "pagos_app")) {
        Write-Host "Esa es la cadena de $usuarioDueno, un servicio. Aqui va la del dueno de las tablas (neondb_owner). Otra vez:" -ForegroundColor Yellow
        continue
    }
    break
}
# Para migrar se usa la conexion directa: el host sin "-pooler".
$hostDirecto = $uri.Host.Replace("-pooler", "")
$baseAPI = $uri.AbsolutePath          # /neondb
$dueno = "postgresql://" + $uri.UserInfo + "@" + $hostDirecto + $baseAPI + $uri.Query
$duenoPagos = "postgresql://" + $uri.UserInfo + "@" + $hostDirecto + "/pagos" + $uri.Query

$api = Get-ClaveUsuario "eventosports_api" "servicio eventosports, DATABASE_URL"
$cola = Get-ClaveUsuario "pagos_cola" "servicio de pagos, COLA_URL"
$app = Get-ClaveUsuario "pagos_app" "servicio de pagos, DATABASE_URL"
$urlAPI = "postgresql://eventosports_api:" + $api.Clave + "@" + $hostDirecto + $baseAPI + $uri.Query
$urlCola = "postgresql://pagos_cola:" + $cola.Clave + "@" + $hostDirecto + $baseAPI + $uri.Query
$urlApp = "postgresql://pagos_app:" + $app.Clave + "@" + $hostDirecto + "/pagos" + $uri.Query

# La migracion no usa el secreto de los tokens, pero la configuracion lo
# exige; este vive solo mientras corre el script.
if (-not $env:JWT_SECRET) {
    $env:JWT_SECRET = [Guid]::NewGuid().ToString("N") + [Guid]::NewGuid().ToString("N")
    $quitarSecreto = $true
}
try {
    Write-Host "1/2 - API: migrando en $hostDirecto, base $($baseAPI.TrimStart('/')), con el dueno $usuarioDueno..."
    $env:MIGRACION_DATABASE_URL = $dueno
    $env:DATABASE_URL = $urlAPI
    $env:MIGRACION_COLA_URL = $urlCola
    $env:DEMO_SEED = "true"
    Push-Location $servidor
    try {
        go run . -migrar
        if ($LASTEXITCODE -ne 0) { throw "La migracion de la API fallo: revise el mensaje de arriba." }
    }
    finally { Pop-Location }

    Write-Host "2/2 - pagos: migrando la base pagos..."
    $env:MIGRACION_DATABASE_URL = $duenoPagos
    $env:DATABASE_URL = $urlApp
    Push-Location $pagos
    try {
        go run . -migrar
        if ($LASTEXITCODE -ne 0) { throw "La migracion de pagos fallo: revise que exista la base pagos en el mismo proyecto de Neon." }
    }
    finally { Pop-Location }
}
finally {
    Remove-Item Env:MIGRACION_DATABASE_URL, Env:DATABASE_URL, Env:MIGRACION_COLA_URL, Env:DEMO_SEED -ErrorAction SilentlyContinue
    if ($quitarSecreto) { Remove-Item Env:JWT_SECRET -ErrorAction SilentlyContinue }
}

Write-Host ""
Write-Host "Listo: las dos bases quedaron migradas."
foreach ($v in @(
        @{ Nueva = $api.Nueva; Url = $urlAPI; Donde = "servicio eventosports, variable DATABASE_URL" },
        @{ Nueva = $cola.Nueva; Url = $urlCola; Donde = "servicio de pagos, variable COLA_URL" },
        @{ Nueva = $app.Nueva; Url = $urlApp; Donde = "servicio de pagos, variable DATABASE_URL" })) {
    if ($v.Nueva) {
        Set-Clipboard -Value $v.Url
        Read-Host "En el portapapeles: la URL para Render, $($v.Donde). Peguela alla y presione Enter para seguir" | Out-Null
    }
    else {
        Write-Host "Sin cambios en Render: $($v.Donde) conserva su clave."
    }
}
Set-Clipboard -Value " "
Write-Host "Portapapeles limpio. No guarde estas URL en ningun archivo del repositorio."
