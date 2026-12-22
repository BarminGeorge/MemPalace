#Requires -Version 7.0
. "$PSScriptRoot/common.ps1"

$state = Get-Deployment
$oldDsn = $env:YDB_DSN
$oldToken = $env:YDB_IAM_TOKEN
try {
    $env:YDB_DSN = $state.ydbDsn
    $env:YDB_IAM_TOKEN = (Invoke-Yc @('iam', 'create-token')).Trim()
    & make -C $RepoRoot yandex-schema
    if ($LASTEXITCODE -ne 0) { throw 'Создание схемы YDB завершилось ошибкой.' }
} finally {
    $env:YDB_DSN = $oldDsn
    $env:YDB_IAM_TOKEN = $oldToken
}
