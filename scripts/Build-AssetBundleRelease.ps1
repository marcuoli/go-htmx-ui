#Requires -Version 7.4
[CmdletBinding(SupportsShouldProcess)]
param(
    [Parameter(Mandatory)][string]$MainRepository,
    [Parameter(Mandatory)][string]$CounterStore,
    [Parameter(Mandatory)][string]$RequestId,
    [Parameter(Mandatory)][string]$Version,
    [ValidateSet('inherit', 'major', 'minor', 'patch')][string]$Bump = 'inherit',
    [Parameter(Mandatory)][string]$Commit,
    [Parameter(Mandatory)][string]$GoExecutable,
    [Parameter(Mandatory)][string]$BuildDirectory,
    [Parameter(Mandatory)][string]$ReleaseDirectory
)

$ErrorActionPreference = 'Stop'
foreach ($path in @($MainRepository, $CounterStore, $GoExecutable, $BuildDirectory, $ReleaseDirectory)) {
    if (-not [IO.Path]::IsPathFullyQualified($path)) { throw "Absolute path required: $path" }
}
$repo = (Resolve-Path -LiteralPath $MainRepository).ProviderPath
$go = (Resolve-Path -LiteralPath $GoExecutable).ProviderPath
foreach ($path in @($BuildDirectory, $ReleaseDirectory)) {
    $resolvedOutput = [IO.Path]::GetFullPath($path).TrimEnd([IO.Path]::DirectorySeparatorChar)
    if ($resolvedOutput.Equals($repo, [StringComparison]::OrdinalIgnoreCase) -or $resolvedOutput.StartsWith($repo.TrimEnd([IO.Path]::DirectorySeparatorChar) + [IO.Path]::DirectorySeparatorChar, [StringComparison]::OrdinalIgnoreCase)) { throw 'Generated output must stay outside source' }
}
$buildRoot = [IO.Path]::GetFullPath($BuildDirectory).TrimEnd([IO.Path]::DirectorySeparatorChar)
$releaseRoot = [IO.Path]::GetFullPath($ReleaseDirectory).TrimEnd([IO.Path]::DirectorySeparatorChar)
if ($buildRoot.Equals($releaseRoot, [StringComparison]::OrdinalIgnoreCase) -or $buildRoot.StartsWith($releaseRoot + [IO.Path]::DirectorySeparatorChar, [StringComparison]::OrdinalIgnoreCase) -or $releaseRoot.StartsWith($buildRoot + [IO.Path]::DirectorySeparatorChar, [StringComparison]::OrdinalIgnoreCase)) { throw 'Keep local tooling and the distribution directory separate' }
$required = [regex]::Match([IO.File]::ReadAllText((Join-Path $repo 'go.mod')), '(?m)^go ([0-9.]+)\s*$').Groups[1].Value
$compiler = & $go version
if ($LASTEXITCODE -ne 0 -or $compiler -notmatch ('go version go' + [regex]::Escape($required) + '\s')) { throw 'Use the exact module/build compiler' }
if ($env:GOWORK -ne 'off' -or $env:CGO_ENABLED -ne '0') { throw 'Release requires GOWORK=off and CGO_ENABLED=0' }
if ($Version -notmatch '^\d+\.\d+\.\d+\+\d{8}\.\d+$' -or $Commit -notmatch '^[a-f0-9]{40}$') { throw 'Full version and commit required' }
$head = & git -C $repo rev-parse HEAD
if ($LASTEXITCODE -ne 0 -or $head -ne $Commit) { throw 'Compile the exact verified source commit' }
& git -C $repo diff --quiet HEAD --
if ($LASTEXITCODE -ne 0) { throw 'Tracked source differs from the verified commit' }
$untracked = & git -C $repo ls-files --others --exclude-standard
if ($LASTEXITCODE -ne 0 -or $untracked) { throw 'Reconcile untracked source before a release build' }
if (Test-Path -LiteralPath $BuildDirectory) { throw 'Build directory already exists; preserve it and use a fresh build transaction' }
if (Test-Path -LiteralPath $ReleaseDirectory) { throw 'Release directory already exists; verify the existing artifact instead of rebuilding it' }

# Shared validation proves canonical primary-main placement, authority binding,
# complete history and the reviewed untracked/ignored VERSION policy. Init and
# migration are explicit separate operator actions; this writer never seeds.
& $go -C $repo tool go-versioning counter-check --repo $repo --main-repo $repo --store $CounterStore --app go-htmx-ui --json
if ($LASTEXITCODE -ne 0) { throw 'Counter authority validation failed' }
if (-not $PSCmdlet.ShouldProcess("$Version at $Commit", 'Reserve, compile, package and inspect compiled asset release')) { return }

$flags = & $go -C $repo tool go-versioning build --repo $repo --main-repo $repo --store $CounterStore --app go-htmx-ui --request-id $RequestId --release --branch main --bump $Bump --version $Version --commit $Commit --format ldflags
if ($LASTEXITCODE -ne 0) { throw 'Release reservation failed; retain its journal/evidence' }
New-Item -ItemType Directory -Path $BuildDirectory -ErrorAction Stop | Out-Null
$executable = Join-Path $BuildDirectory $(if ($IsWindows) { 'go-htmx-ui.exe' } else { 'go-htmx-ui' })
& $go -C $repo build -trimpath -ldflags ($flags -join "`n") -o $executable ./cmd/go-htmx-ui
if ($LASTEXITCODE -ne 0) { throw 'Asset tool build failed; attempt remains consumed' }
$infoText = & $executable version --json
if ($LASTEXITCODE -ne 0) { throw 'Built metadata unavailable' }
$info = ($infoText -join "`n") | ConvertFrom-Json
if ($info.version -ne $Version -or $info.commit -ne $Commit -or $info.overall_build_number -lt 1 -or -not $info.build_counter_id -or -not $info.build_time) { throw 'Built metadata differs from release reservation' }

$packageName = "go-htmx-ui-assets-$Version.zip"
$package = Join-Path $BuildDirectory $packageName
& $executable assets --output $package
if ($LASTEXITCODE -ne 0) { throw 'Compiled asset packaging/inspection failed' }
& $executable assets --verify $package
if ($LASTEXITCODE -ne 0) { throw 'Final artifact inspection failed' }
$hash = (Get-FileHash -LiteralPath $package -Algorithm SHA256).Hash.ToLowerInvariant()
$infoPath = Join-Path $BuildDirectory 'build-info.json'
$checksumPath = Join-Path $BuildDirectory 'checksums.txt'
([ordered]@{ version = $info.version; commit = $info.commit; build_time = $info.build_time; overall_build_number = $info.overall_build_number; build_counter_id = $info.build_counter_id; compiler = $compiler; package = $packageName; sha256 = $hash }) |
    ConvertTo-Json | Set-Content -LiteralPath $infoPath -Encoding utf8NoBOM
"$hash  $packageName" | Set-Content -LiteralPath $checksumPath -Encoding utf8NoBOM

# Only this reviewed non-source set crosses the distribution boundary. The
# locally retained executable/metadata are not part of the public asset ZIP.
New-Item -ItemType Directory -Path $ReleaseDirectory -ErrorAction Stop | Out-Null
foreach ($name in @($packageName, 'build-info.json', 'checksums.txt')) {
    $source = Join-Path $BuildDirectory $name
    $target = Join-Path $ReleaseDirectory $name
    Copy-Item -LiteralPath $source -Destination $target -ErrorAction Stop
    if ((Get-FileHash -LiteralPath $source).Hash -ne (Get-FileHash -LiteralPath $target).Hash) { throw "Release copy differs: $name" }
}
& $executable assets --verify (Join-Path $ReleaseDirectory $packageName)
if ($LASTEXITCODE -ne 0) { throw 'Copied release artifact failed inspection' }
Write-Output "Verified local build: $BuildDirectory"
Write-Output "Verified executable: $executable"
Write-Output "Verified release output: $ReleaseDirectory"
Write-Output "Verified primary package: $(Join-Path $ReleaseDirectory $packageName)"
