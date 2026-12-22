$ErrorActionPreference = 'Stop'
$RepoRoot = (Resolve-Path (Join-Path $PSScriptRoot '../..')).Path
$StateFile = Join-Path $PSScriptRoot '.state.json'

function Invoke-Yc {
    param([string[]]$Arguments)
    if ($env:YDX_PROFILE) { $Arguments += @('--profile', $env:YDX_PROFILE) }
    & yc @Arguments
    if ($LASTEXITCODE -ne 0) { throw "yc $($Arguments[0..1] -join ' ') завершился с кодом $LASTEXITCODE" }
}

function Get-YcJson {
    param([string[]]$Arguments)
    Invoke-Yc ($Arguments + @('--format', 'json')) | ConvertFrom-Json
}

function Find-YcResource {
    param([string[]]$Resource, [string[]]$Scope, [string]$Name)
    Get-YcJson ($Resource + 'list' + $Scope) | Where-Object name -eq $Name
}

function Get-Deployment {
    if (-not (Test-Path -LiteralPath $StateFile)) {
        throw 'Сначала выполните make yandex-bootstrap либо получите .state.json у владельца стенда.'
    }
    Get-Content -Raw -LiteralPath $StateFile | ConvertFrom-Json
}

function Get-ReleaseVersion {
    if ($env:YDX_VERSION) {
        if ($env:YDX_VERSION -notmatch '^[A-Za-z0-9][A-Za-z0-9_.-]{0,80}$') {
            throw 'YDX_VERSION содержит недопустимые символы.'
        }
        return $env:YDX_VERSION
    }
    $revision = & git -C $RepoRoot rev-parse --short HEAD
    if ($LASTEXITCODE -ne 0) { throw 'Не удалось определить версию Git.' }
    "$revision-$([DateTime]::UtcNow.ToString('yyyyMMddTHHmmssfffZ'))"
}
