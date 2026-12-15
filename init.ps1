#requires -Version 5.1
param(
    [ValidateSet('modelscope', 'huggingface', 'hf-mirror')]
    [string]$Source = 'modelscope',
    [string]$Destination,
    [switch]$All,
    [switch]$RuntimeOnly,
    [switch]$SkipRuntime,
    [switch]$List,
    [switch]$Force
)

$ErrorActionPreference = 'Stop'
$ScriptRoot = Split-Path -Parent $MyInvocation.MyCommand.Path

$Models = @(
    [pscustomobject]@{
        Repository = 'tencent/Hy-MT2-7B-GGUF'
        ModelScopeRepository = 'Tencent-Hunyuan/Hy-MT2-7B-GGUF'
        Name = 'Hy-MT2-7B-Q4_K_M.gguf'
        RelativePath = 'gguf/chat/Hy-MT2-7B-Q4_K_M.gguf'
        Size = [int64]4624648896
        Sha256 = '9f96256500f3fc1ab4d64336b58f52a949a95ad7516b0c229476eef782f9f77b'
        Optional = $false
    },
    [pscustomobject]@{
        Repository = 'tencent/Hy-MT2-7B-GGUF'
        ModelScopeRepository = 'Tencent-Hunyuan/Hy-MT2-7B-GGUF'
        Name = 'HY-MT2-7B-Q6_K.gguf'
        RelativePath = 'gguf/chat/HY-MT2-7B-Q6_K.gguf'
        Size = [int64]6164482720
        Sha256 = '88ef0aba59952a4cfe4be36cb5baf797dbb370bc60e9dcbd7297036021e52831'
        Optional = $true
    },
    [pscustomobject]@{
        Repository = 'IndexTeam/Index-Translate-9B-GGUF'
        ModelScopeRepository = 'IndexTeam/Index-Translate-9B-GGUF'
        Name = 'Index-Translate-9B.Q4_K_M.gguf'
        RelativePath = 'gguf/chat/Index-Translate-9B.Q4_K_M.gguf'
        Size = [int64]5780090304
        Sha256 = '9cc6758b0007f4cbf42ea3400768cbff91ae74ef8d640e467158348426d33713'
        Optional = $false
    },
    [pscustomobject]@{
        Repository = 'IndexTeam/Index-Translate-9B-GGUF'
        ModelScopeRepository = 'IndexTeam/Index-Translate-9B-GGUF'
        Name = 'Index-Translate-9B.Q5_K_M.gguf'
        RelativePath = 'gguf/chat/Index-Translate-9B.Q5_K_M.gguf'
        Size = [int64]6642544064
        Sha256 = '46910038bdc6a1c95f18d4e87651ce8df408aa7759757bfac5347bbf69f64439'
        Optional = $true
    },
    [pscustomobject]@{
        Repository = 'IndexTeam/Index-Translate-9B-GGUF'
        ModelScopeRepository = 'IndexTeam/Index-Translate-9B-GGUF'
        Name = 'Index-Translate-9B.mmproj-Q8_0.gguf'
        RelativePath = 'gguf/vl/Index-Translate-9B.mmproj-Q8_0.gguf'
        Size = [int64]620690272
        Sha256 = '0c654bbb219cea5dbb80656ec506e308c82b06aac7287f7636b9b6d06a44b957'
        Optional = $false
    },
    [pscustomobject]@{
        Repository = 'IndexTeam/Index-Translate-2B-GGUF'
        ModelScopeRepository = 'IndexTeam/Index-Translate-2B-GGUF'
        Name = 'Index-Translate-2B.Q4_K_M.gguf'
        RelativePath = 'gguf/chat/Index-Translate-2B.Q4_K_M.gguf'
        Size = [int64]1312164352
        Sha256 = '044b313d29342bd3b2c77cbb64023ca0d209bd9b3247763f9d162767ef2d746a'
        Optional = $false
    },
    [pscustomobject]@{
        Repository = 'IndexTeam/Index-Translate-2B-GGUF'
        ModelScopeRepository = 'IndexTeam/Index-Translate-2B-GGUF'
        Name = 'Index-Translate-2B.Q3_K_M.gguf'
        RelativePath = 'gguf/chat/Index-Translate-2B.Q3_K_M.gguf'
        Size = [int64]1127802368
        Sha256 = '230306b90b65af599dd86a003b170824f694952ae1e8e7addacdababfc750de5'
        Optional = $true
    },
    [pscustomobject]@{
        Repository = 'PaddlePaddle/PaddleOCR-VL-1.6-GGUF'
        ModelScopeRepository = 'PaddlePaddle/PaddleOCR-VL-1.6-GGUF'
        Name = 'PaddleOCR-VL-1.6-GGUF.gguf'
        RelativePath = 'gguf/vl/PaddleOCR-VL-1.6-GGUF.gguf'
        Size = [int64]935769056
        Sha256 = 'f3ae46ec885050acf4b3d31944431e1fd90d50664fb09126af4a3c050ba14ee8'
        Optional = $false
    },
    [pscustomobject]@{
        Repository = 'PaddlePaddle/PaddleOCR-VL-1.6-GGUF'
        ModelScopeRepository = 'PaddlePaddle/PaddleOCR-VL-1.6-GGUF'
        Name = 'PaddleOCR-VL-1.6-GGUF-mmproj.gguf'
        RelativePath = 'gguf/vl/PaddleOCR-VL-1.6-GGUF-mmproj.gguf'
        Size = [int64]881770560
        Sha256 = '204d757d7610d9b3faab10d506d69e5b244e32bf765e2bab2d0167e65e0a058a'
        Optional = $false
    },
    [pscustomobject]@{
        Repository = 'ggerganov/whisper.cpp'
        ModelScopeRepository = 'cjc1887415157/whisper.cpp'
        Name = 'ggml-small.bin'
        RelativePath = 'gguf/whisper/ggml-small.bin'
        Size = [int64]487601967
        Sha256 = '1be3a9b2063867b937e64e2ec7483364a79917e157fa98c5d94b5c1fffea987b'
        Optional = $false
    },
    [pscustomobject]@{
        Repository = 'ggerganov/whisper.cpp'
        ModelScopeRepository = 'timeless/whispercpp'
        Name = 'ggml-large-v3-turbo-q5_0.bin'
        RelativePath = 'gguf/whisper/ggml-large-v3-turbo-q5_0.bin'
        Size = [int64]574041195
        Sha256 = '394221709cd5ad1f40c46e6031ca61bce88931e6e088c188294c6d5a55ffa7e2'
        Optional = $false
    }
)

$Runtimes = @(
    [pscustomobject]@{
        Name = 'llama.cpp b11982'
        Archive = 'llama-b11982-bin-win-cpu-x64.zip'
        Url = 'https://github.com/ggml-org/llama.cpp/releases/download/b11982/llama-b11982-bin-win-cpu-x64.zip'
        Size = [int64]24408458
        Sha256 = '20cd898fafc269657df8de946b06ef37dcf6b783dfa43d28ac6d187bb6ebfe1e'
        Directory = 'llamacpp'
        Executable = 'llama-server.exe'
    },
    [pscustomobject]@{
        Name = 'whisper.cpp v1.8.2'
        Archive = 'whisper-bin-x64.zip'
        Url = 'https://github.com/ggml-org/whisper.cpp/releases/download/v1.8.2/whisper-bin-x64.zip'
        Size = [int64]3832432
        Sha256 = 'b1514ebc099765e39fa37eb780b92a140a94c86bb0b3b3d98226b38825979732'
        Directory = 'whispercpp'
        Executable = 'whisper-server.exe'
    }
)

if ($RuntimeOnly -and $SkipRuntime) {
    throw '-RuntimeOnly 和 -SkipRuntime 不能同时使用。'
}

$SelectedModels = @($Models | Where-Object { $All -or -not $_.Optional })

function Format-Size {
    param([int64]$Bytes)
    if ($Bytes -ge 1GB) { return '{0:N2} GB' -f ($Bytes / 1GB) }
    return '{0:N1} MB' -f ($Bytes / 1MB)
}

function Get-ModelUrl {
    param($Model)
    $Repository = $Model.Repository
    $BaseUrl = 'https://huggingface.co'
    $Revision = 'main'
    if ($Source -eq 'modelscope') {
        $Repository = $Model.ModelScopeRepository
        $BaseUrl = 'https://modelscope.cn/models'
        $Revision = 'master'
    } elseif ($Source -eq 'hf-mirror') {
        $BaseUrl = 'https://hf-mirror.com'
    }
    return "$BaseUrl/$Repository/resolve/$Revision/$($Model.Name)?download=true"
}

if ($List) {
    $SelectedModels | Select-Object `
        @{ Name = '文件'; Expression = { $_.RelativePath } },
        @{ Name = '大小'; Expression = { Format-Size $_.Size } },
        @{ Name = '默认'; Expression = { -not $_.Optional } } |
        Format-Table -AutoSize | Out-String | Write-Host
    $Total = ($SelectedModels | Measure-Object -Property Size -Sum).Sum
    Write-Host "模型总计：$(Format-Size $Total)；运行组件约 $(Format-Size (($Runtimes | Measure-Object -Property Size -Sum).Sum))。"
    Write-Host "下载源：$Source"
    return
}

if ([string]::IsNullOrWhiteSpace($Destination)) {
    if (Test-Path -LiteralPath (Join-Path $ScriptRoot 'EasyWork.exe')) {
        $Destination = $ScriptRoot
    } else {
        $Destination = Join-Path $ScriptRoot 'local/build'
    }
}
$Destination = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($Destination)
$TempPath = Join-Path $Destination '.easywork-init'
$script:Downloaded = 0
$script:Skipped = 0

function Test-FileIntegrity {
    param([string]$Path, [int64]$Size, [string]$Sha256)
    if (-not (Test-Path -LiteralPath $Path -PathType Leaf)) { return $false }
    $Item = Get-Item -LiteralPath $Path
    if ($Item.Length -ne $Size) { return $false }
    return (Get-FileHash -LiteralPath $Path -Algorithm SHA256).Hash.Equals($Sha256, [StringComparison]::OrdinalIgnoreCase)
}

function Receive-File {
    param(
        [string]$Url,
        [string]$Path,
        [int64]$Size,
        [string]$Sha256,
        [string]$DisplayName
    )

    if (Test-FileIntegrity -Path $Path -Size $Size -Sha256 $Sha256) {
        Write-Host "[跳过] $DisplayName 已存在且校验通过。"
        $script:Skipped++
        return
    }
    if ((Test-Path -LiteralPath $Path) -and -not $Force) {
        throw "$DisplayName 已存在，但大小或 SHA-256 不正确。请移走该文件，或使用 -Force 允许替换。"
    }

    $Parent = Split-Path -Parent $Path
    New-Item -ItemType Directory -Path $Parent -Force | Out-Null
    $PartPath = "$Path.part"
    if ((Test-Path -LiteralPath $PartPath) -and (Get-Item -LiteralPath $PartPath).Length -gt $Size) {
        Remove-Item -LiteralPath $PartPath -Force
    }

    if (-not (Test-Path -LiteralPath $PartPath) -or (Get-Item -LiteralPath $PartPath).Length -lt $Size) {
        $ResumeBytes = 0
        if (Test-Path -LiteralPath $PartPath) {
            $ResumeBytes = (Get-Item -LiteralPath $PartPath).Length
        }
        Write-Host "[下载] $DisplayName（$(Format-Size $Size)，已缓存 $(Format-Size $ResumeBytes)）"
        Write-Host "       $Url"
        & curl.exe --fail --location --progress-bar --show-error `
            --continue-at - --output $PartPath `
            --retry 5 --retry-delay 3 --retry-all-errors --connect-timeout 30 `
            --speed-limit 10240 --speed-time 120 $Url
        if ($LASTEXITCODE -ne 0) {
            throw "下载失败：$DisplayName。保留 .part 文件，重新运行脚本可继续下载。"
        }
    }

    if (-not (Test-FileIntegrity -Path $PartPath -Size $Size -Sha256 $Sha256)) {
        $ActualSize = if (Test-Path -LiteralPath $PartPath) { (Get-Item -LiteralPath $PartPath).Length } else { 0 }
        if ($ActualSize -ne $Size) {
            throw "下载不完整：$DisplayName（预期 $Size 字节，实际 $ActualSize 字节）。重新运行脚本可继续下载。"
        }
        Remove-Item -LiteralPath $PartPath -Force
        throw "SHA-256 校验失败：$DisplayName。已删除损坏的临时文件，请重新运行脚本。"
    }

    Move-Item -LiteralPath $PartPath -Destination $Path -Force
    $script:Downloaded++
    Write-Host "[完成] $DisplayName"
}

function Install-Runtime {
    param($Runtime)

    $TargetDirectory = Join-Path $Destination $Runtime.Directory
    $ExecutablePath = Join-Path $TargetDirectory $Runtime.Executable
    if ((Test-Path -LiteralPath $ExecutablePath -PathType Leaf) -and -not $Force) {
        Write-Host "[跳过] $($Runtime.Name)：$ExecutablePath 已存在。"
        $script:Skipped++
        return
    }

    New-Item -ItemType Directory -Path $TempPath -Force | Out-Null
    $ArchivePath = Join-Path $TempPath $Runtime.Archive
    Receive-File -Url $Runtime.Url -Path $ArchivePath -Size $Runtime.Size -Sha256 $Runtime.Sha256 -DisplayName $Runtime.Name

    $ExtractPath = Join-Path $TempPath ($Runtime.Directory + '-extract')
    if (Test-Path -LiteralPath $ExtractPath) {
        Remove-Item -LiteralPath $ExtractPath -Recurse -Force
    }
    New-Item -ItemType Directory -Path $ExtractPath -Force | Out-Null
    Expand-Archive -LiteralPath $ArchivePath -DestinationPath $ExtractPath -Force

    $ContentRoot = $ExtractPath
    $Entries = @(Get-ChildItem -LiteralPath $ExtractPath -Force)
    if ($Entries.Count -eq 1 -and $Entries[0].PSIsContainer) {
        $ContentRoot = $Entries[0].FullName
    }
    New-Item -ItemType Directory -Path $TargetDirectory -Force | Out-Null
    Copy-Item -Path (Join-Path $ContentRoot '*') -Destination $TargetDirectory -Recurse -Force
    if (-not (Test-Path -LiteralPath $ExecutablePath -PathType Leaf)) {
        throw "$($Runtime.Name) 解压后未找到 $($Runtime.Executable)。"
    }

    Remove-Item -LiteralPath $ExtractPath -Recurse -Force
    Remove-Item -LiteralPath $ArchivePath -Force
    Write-Host "[完成] $($Runtime.Name) 已安装到 $TargetDirectory"
}

Write-Host "EasyWork 初始化目录：$Destination"
Write-Host "模型下载源：$Source"
Write-Host '如果 EasyWork 正在运行，请先退出程序，再初始化或更新运行组件。'

if (-not $SkipRuntime) {
    foreach ($Runtime in $Runtimes) {
        Install-Runtime $Runtime
    }
}

if (-not $RuntimeOnly) {
    foreach ($Model in $SelectedModels) {
        $Path = Join-Path $Destination ($Model.RelativePath -replace '/', [IO.Path]::DirectorySeparatorChar)
        Receive-File -Url (Get-ModelUrl $Model) -Path $Path -Size $Model.Size -Sha256 $Model.Sha256 -DisplayName $Model.Name
    }
}

if ((Test-Path -LiteralPath $TempPath) -and @(Get-ChildItem -LiteralPath $TempPath -Force).Count -eq 0) {
    Remove-Item -LiteralPath $TempPath -Force
}
Write-Host "初始化完成。新下载或更新 $($script:Downloaded) 个文件，跳过 $($script:Skipped) 个已有文件。"
