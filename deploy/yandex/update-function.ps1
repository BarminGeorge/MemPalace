#Requires -Version 7.0
param([string]$PackageOnly)

. "$PSScriptRoot/common.ps1"

$source = Join-Path $PSScriptRoot 'frontend'
$stage = Join-Path ([IO.Path]::GetTempPath()) "mempalace-front-$([guid]::NewGuid())"
$archive = "$stage.zip"
try {
    New-Item -ItemType Directory -Path $stage | Out-Null
    Copy-Item -LiteralPath "$source/index.js", "$source/core.js" -Destination $stage
    $web = Join-Path $stage 'web'
    Copy-Item -LiteralPath "$RepoRoot/frontend/web" -Destination $web -Recurse
    foreach ($path in @('login.html', 'js/pages/login.js', 'js/core.js')) {
        Remove-Item -LiteralPath (Join-Path $web $path)
    }
    Compress-Archive -Path "$stage/*" -DestinationPath $archive
    if ($PackageOnly) {
        Copy-Item -LiteralPath $archive -Destination $PackageOnly
        return
    }
    $state = Get-Deployment
    $version = Get-ReleaseVersion
    Invoke-Yc @('serverless', 'function', 'version', 'create',
        '--function-id', $state.functionId, '--folder-id', $state.folderId,
        '--runtime', 'nodejs22', '--entrypoint', 'index.handler', '--memory', '128m',
        '--execution-timeout', '5s', '--source-path', $archive,
        '--environment', "FRONT_VERSION=$version", '--no-logging')
} finally {
    # Delete only the temporary directory created by this invocation.
    if (Test-Path -LiteralPath $stage) {
        Get-ChildItem -LiteralPath $stage -File -Recurse | Remove-Item
        Get-ChildItem -LiteralPath $stage -Directory -Recurse |
            Sort-Object { $_.FullName.Length } -Descending | Remove-Item
        Remove-Item -LiteralPath $stage
    }
    if (Test-Path -LiteralPath $archive) { Remove-Item -LiteralPath $archive }
}
