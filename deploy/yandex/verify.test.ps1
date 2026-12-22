#Requires -Version 7.0
$ErrorActionPreference = 'Stop'

function Invoke-WebRequest {
    param([string]$Uri, [string]$Method, [string]$ContentType, [int]$TimeoutSec, [string]$Body)

    switch -Regex ($Uri) {
        '/$' { @{ Content = '<script src="/js/core.js"></script>' } }
        '/js/core\.js$' { @{ Content = 'window.MP_FRONT_VERSION = "test";' } }
        '/api/rounds$' {
            @{
                Content = '{"id":"test","display":["1","2","3"]}'
                Headers = @{ 'X-MemPalace-Replica' = 'a' }
            }
        }
        '/api/rounds/test/check$' {
            @{
                Content = '{"success":true}'
                Headers = @{ 'X-MemPalace-Replica' = 'b' }
            }
        }
        default { throw "Unexpected URL: $Uri" }
    }
}

$verification = @{ Calls = 0; Written = "" }
function Invoke-RestMethod {
    param([string]$Uri, [int]$TimeoutSec)

    if ($Uri.EndsWith('/api/config')) { return @{ defaultType = 'numbers' } }
    if (-not $Uri.EndsWith('/api/version')) { throw "Unexpected URL: $Uri" }
    $verification.Calls++
    @{ version = 'test'; instance = $(if ($verification.Calls -eq 1) { 'a' } else { 'b' }) }
}

function Set-Content {
    param([string]$LiteralPath, [string]$Encoding, [string]$Value, [switch]$NoNewline)

    if (-not $LiteralPath.EndsWith('yandex-serverless.md')) { throw "Unexpected path: $LiteralPath" }
    $verification.Written = $Value
}

$url = 'https://test.apigw.yandexcloud.net'
$result = & "$PSScriptRoot/verify.ps1" -Url $url -RecordUrl
if ($result -ne $url -or -not $verification.Written.Contains("[Открыть MemPalace]($url)")) {
    throw 'The verified URL must be printed and recorded in the deployment document.'
}
'Deployment URL recorded after verification.'
