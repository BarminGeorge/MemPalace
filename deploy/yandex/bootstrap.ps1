#Requires -Version 7.0
. "$PSScriptRoot/common.ps1"

$cloudId = $env:YDX_CLOUD_ID
if (-not $cloudId) { $cloudId = (Invoke-Yc @('config', 'get', 'cloud-id')).Trim() }
if (-not $cloudId) { throw 'Укажите YDX_CLOUD_ID либо cloud-id в профиле yc.' }
$null = Get-YcJson @('resource-manager', 'cloud', 'get', $cloudId, '--retry', '0')
$cloudScope = @('--cloud-id', $cloudId)
$folder = Find-YcResource @('resource-manager', 'folder') $cloudScope 'mempalace-serverless'
if (-not $folder) {
    $folder = Get-YcJson (@('resource-manager', 'folder', 'create', '--name', 'mempalace-serverless') + $cloudScope)
}
$scope = @('--folder-id', $folder.id)

function Get-OrCreate {
    param([string[]]$Resource, [string]$Name, [string[]]$Extra = @())
    $existing = Find-YcResource $Resource $scope $Name
    if ($existing) { return $existing }
    Get-YcJson ($Resource + 'create' + @('--name', $Name) + $scope + $Extra)
}

$gatewayAccount = Get-OrCreate @('iam', 'service-account') 'mempalace-gateway'
$runtimeAccount = Get-OrCreate @('iam', 'service-account') 'mempalace-runtime'
$registry = Get-OrCreate @('container', 'registry') 'mempalace'
$ydb = Get-OrCreate @('ydb', 'database') 'mempalace' @('--serverless', '--sls-storage-size', '1GB')
$ydb = Get-YcJson (@('ydb', 'database', 'get', $ydb.id) + $scope)
$front = Get-OrCreate @('serverless', 'function') 'mempalace-front'
$replicaA = Get-OrCreate @('serverless', 'container') 'mempalace-a'
$replicaB = Get-OrCreate @('serverless', 'container') 'mempalace-b'

foreach ($role in @('functions.functionInvoker', 'serverless-containers.containerInvoker')) {
    Invoke-Yc @('resource-manager', 'folder', 'add-access-binding', $folder.id,
        '--role', $role, '--service-account-id', $gatewayAccount.id)
}
Invoke-Yc @('container', 'registry', 'add-access-binding', $registry.id,
    '--role', 'container-registry.images.puller', '--service-account-id', $runtimeAccount.id)
Invoke-Yc @('ydb', 'database', 'add-access-binding', $ydb.id,
    '--role', 'ydb.editor', '--service-account-id', $runtimeAccount.id)

$state = [ordered]@{
    cloudId = $cloudId
    folderId = $folder.id
    registryId = $registry.id
    databaseId = $ydb.id
    ydbDsn = $ydb.endpoint
    runtimeAccountId = $runtimeAccount.id
    functionId = $front.id
    containers = @{ a = $replicaA.id; b = $replicaB.id }
}
$state | ConvertTo-Json | Set-Content -Encoding utf8NoBOM -LiteralPath $StateFile

$previousVersion = $env:YDX_VERSION
try {
    $env:YDX_VERSION = Get-ReleaseVersion
    & "$PSScriptRoot/create-schema.ps1"
    & "$PSScriptRoot/update-function.ps1"
    & "$PSScriptRoot/update-containers.ps1"
} finally {
    $env:YDX_VERSION = $previousVersion
}

$spec = (Get-Content -Raw -LiteralPath "$PSScriptRoot/gateway.yaml").
    Replace('__GATEWAY_ACCOUNT__', $gatewayAccount.id).
    Replace('__FUNCTION__', $front.id).
    Replace('__CONTAINER_A__', $replicaA.id).
    Replace('__CONTAINER_B__', $replicaB.id)
$specFile = Join-Path ([IO.Path]::GetTempPath()) "mempalace-gateway-$([guid]::NewGuid()).yaml"
try {
    Set-Content -LiteralPath $specFile -Value $spec -Encoding utf8NoBOM
    $gateway = Find-YcResource @('serverless', 'api-gateway') $scope 'mempalace'
    $release = @('--spec', $specFile, '--canary-weight', '50',
        '--canary-variables', "replica=$($replicaB.id)", '--no-logging') + $scope
    if ($gateway) {
        $gateway = Get-YcJson (@('serverless', 'api-gateway', 'update', $gateway.id) + $release)
    } else {
        $gateway = Get-YcJson (@('serverless', 'api-gateway', 'create', '--name', 'mempalace') + $release)
    }
} finally {
    if (Test-Path -LiteralPath $specFile) { Remove-Item -LiteralPath $specFile }
}
$state.gatewayId = $gateway.id
$state.url = "https://$($gateway.domain)"
$state | ConvertTo-Json | Set-Content -Encoding utf8NoBOM -LiteralPath $StateFile
& "$PSScriptRoot/verify.ps1" -Url $state.url -RecordUrl
