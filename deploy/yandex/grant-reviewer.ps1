#Requires -Version 7.0
param([string]$Email = $(if ($env:YDX_REVIEWER) { $env:YDX_REVIEWER } else { 'digisturm@yandex.ru' }))

. "$PSScriptRoot/common.ps1"
if ($Email -notmatch '^([a-zA-Z0-9._-]+)@(yandex\.(ru|com)|ya\.ru)$') {
    throw 'Укажите проверяющего с аккаунтом Яндекса.'
}
$login = $Matches[1]
$state = Get-Deployment
$folder = Get-YcJson @('resource-manager', 'folder', 'get', $state.folderId)
if ($folder.name -ne 'mempalace-serverless') { throw 'Ожидался каталог mempalace-serverless.' }

foreach ($role in @('viewer', 'functions.editor', 'serverless-containers.editor')) {
    Invoke-Yc @('resource-manager', 'folder', 'add-access-binding', $folder.id,
        '--role', $role, '--user-yandex-login', $login)
}
Invoke-Yc @('container', 'registry', 'add-access-binding', $state.registryId,
    '--role', 'container-registry.images.pusher', '--user-yandex-login', $login)
Invoke-Yc @('ydb', 'database', 'add-access-binding', $state.databaseId,
    '--role', 'ydb.editor', '--user-yandex-login', $login)
Invoke-Yc @('iam', 'service-account', 'add-access-binding', $state.runtimeAccountId,
    '--role', 'iam.serviceAccounts.user', '--user-yandex-login', $login)
