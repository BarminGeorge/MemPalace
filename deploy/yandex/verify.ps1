#Requires -Version 7.0
param([string]$Url = $env:YDX_URL, [switch]$RecordUrl)

. "$PSScriptRoot/common.ps1"
if (-not $Url) { $Url = (Get-Deployment).url }
if ($Url -notmatch '^https://[^/]+/?$') { throw 'Требуется HTTPS URL API Gateway.' }
$Url = $Url.TrimEnd('/')

$frontPage = Invoke-WebRequest "$Url/" -TimeoutSec 30
if ($frontPage.Content -notmatch '/js/core\.js') { throw 'Стартовая страница тренажёра недоступна.' }
$core = Invoke-WebRequest "$Url/js/core.js" -TimeoutSec 30
if ($core.Content -notmatch 'MP_FRONT_VERSION = "') { throw 'В статическом фронте отсутствует версия.' }
$config = Invoke-RestMethod "$Url/api/config" -TimeoutSec 30
if (-not $config.defaultType) { throw 'API конфигурации не ответил.' }

$replicas = @{}
for ($i = 0; $i -lt 24 -and $replicas.Count -lt 2; $i++) {
    $version = Invoke-RestMethod "$Url/api/version" -TimeoutSec 30
    if (-not $version.version -or $version.instance -notin @('a', 'b')) {
        throw 'Некорректная версия или идентификатор реплики.'
    }
    $replicas[$version.instance] = $version.version
}
if ($replicas.Count -ne 2) { throw 'API Gateway не показал обе реплики.' }

$crossed = $false
for ($i = 0; $i -lt 12 -and -not $crossed; $i++) {
    $create = Invoke-WebRequest "$Url/api/rounds" -Method Post -ContentType 'application/json' -TimeoutSec 30 `
        -Body '{"type":"numbers","length":3,"memorize_sec":3}'
    $round = $create.Content | ConvertFrom-Json
    $answer = @{ answer = @($round.display) } | ConvertTo-Json -Compress
    $check = Invoke-WebRequest "$Url/api/rounds/$($round.id)/check" -Method Post -TimeoutSec 30 `
        -ContentType 'application/json' -Body $answer
    if (-not ($check.Content | ConvertFrom-Json).success) { throw 'Раунд не прошёл проверку.' }
    $creator = [string]$create.Headers['X-MemPalace-Replica']
    $checker = [string]$check.Headers['X-MemPalace-Replica']
    if ($creator -notin @('a', 'b') -or $checker -notin @('a', 'b')) {
        throw 'В ответе API отсутствует идентификатор реплики.'
    }
    $crossed = $creator -ne $checker
}
if (-not $crossed) { throw 'Не удалось создать и проверить один раунд на разных репликах.' }
Write-Host "HTTPS, фронт и общий раунд YDB проверены. Реплики a=$($replicas.a), b=$($replicas.b)."
if ($RecordUrl) {
    $documentPath = Join-Path $RepoRoot 'docs/yandex-serverless.md'
    $document = Get-Content -LiteralPath $documentPath -Raw
    $address = '(?m)^\*\*Публичный HTTPS-адрес:\*\* [^\r\n]*'
    if ($document -notmatch $address) { throw 'Строка адреса отсутствует в документации.' }
    $document = $document -replace $address, "**Публичный HTTPS-адрес:** [Открыть MemPalace]($Url)"
    Set-Content -LiteralPath $documentPath -Encoding utf8NoBOM -Value $document -NoNewline
}
Write-Output $Url
