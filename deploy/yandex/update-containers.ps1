#Requires -Version 7.0
. "$PSScriptRoot/common.ps1"

$state = Get-Deployment
$version = Get-ReleaseVersion
$image = "cr.yandex/$($state.registryId)/mempalace:$version"
& make -C $RepoRoot yandex-build-image "IMAGE=$image"
if ($LASTEXITCODE -ne 0) { throw 'Сборка контейнера завершилась ошибкой.' }
Invoke-Yc @('container', 'registry', 'configure-docker')
& docker push $image
if ($LASTEXITCODE -ne 0) { throw 'Публикация образа завершилась ошибкой.' }

foreach ($replica in @('a', 'b')) {
    $containerId = $state.containers.$replica
    Invoke-Yc @('serverless', 'container', 'revision', 'deploy',
        '--container-id', $containerId, '--folder-id', $state.folderId,
        '--image', $image, '--service-account-id', $state.runtimeAccountId,
        '--cores', '1', '--core-fraction', '100', '--memory', '256m',
        '--concurrency', '8', '--execution-timeout', '20s', '--no-logging',
        '--environment', "YDB_DSN=$($state.ydbDsn),BACK_VERSION=$version,REPLICA_ID=$replica,GIN_MODE=release")
}
