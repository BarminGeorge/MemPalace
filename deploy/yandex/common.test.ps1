#Requires -Version 7.0
$ErrorActionPreference = 'Stop'
. "$PSScriptRoot/common.ps1"

$script:calls = [System.Collections.ArrayList]::new()
$script:getFolder = $null

function Get-YcJson {
    param([string[]]$Arguments)
    [void]$script:calls.Add(($Arguments -join ' '))
    if ($Arguments[0] -eq 'resource-manager' -and $Arguments[1] -eq 'cloud' -and $Arguments[2] -eq 'get') {
        return @{}
    }
    if ($Arguments[0] -eq 'resource-manager' -and $Arguments[1] -eq 'folder' -and $Arguments[2] -eq 'get') {
        return $script:getFolder
    }
    if ($Arguments[0] -eq 'resource-manager' -and $Arguments[1] -eq 'folder' -and $Arguments[2] -eq 'list') {
        return @()
    }
    if ($Arguments[0] -eq 'resource-manager' -and $Arguments[1] -eq 'folder' -and $Arguments[2] -eq 'create') {
        return @{ id = 'created'; cloud_id = 'c1' }
    }
    throw "Unexpected yc call: $($Arguments -join ' ')"
}

function Assert-Equal {
    param($Actual, $Expected, [string]$Message)
    if ($Actual -ne $Expected) { throw "$Message (expected '$Expected', got '$Actual')" }
}

# Existing folder avoids cloud-level calls.
$script:calls.Clear()
$script:getFolder = @{ id = 'existing'; cloud_id = 'c1' }
$folder = Resolve-DeploymentFolder -CloudId 'c1' -FolderId 'existing'
Assert-Equal $folder.id 'existing' 'Existing folder must be reused.'
Assert-Equal $script:calls.Count 1 'Existing folder must be fetched without cloud calls.'
Assert-Equal $script:calls[0] 'resource-manager folder get existing' 'Existing folder must be fetched by id.'

# Folder from another cloud is rejected.
$script:getFolder = @{ id = 'existing'; cloud_id = 'c2' }
$rejected = $false
try {
    $null = Resolve-DeploymentFolder -CloudId 'c1' -FolderId 'existing'
} catch {
    $rejected = $true
}
if (-not $rejected) { throw 'Folder from another cloud must be rejected.' }

# Without folder id, dedicated folder is found or created in the cloud.
$script:calls.Clear()
$script:getFolder = $null
$folder = Resolve-DeploymentFolder -CloudId 'c1' -FolderId ''
Assert-Equal $folder.id 'created' 'Missing folder must be created.'
Assert-Equal $script:calls[0] 'resource-manager cloud get c1 --retry 0' 'Cloud must be validated first.'
Assert-Equal $script:calls[1] 'resource-manager folder list --cloud-id c1' 'Dedicated folder must be looked up in the cloud.'
Assert-Equal $script:calls[2] 'resource-manager folder create --name mempalace-serverless --cloud-id c1' 'Missing folder must be created in the cloud.'

'Deployment folder resolution passed.'
