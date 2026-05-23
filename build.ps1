# =====================================================================
# acp-cli 多平台交叉编译脚本（PowerShell 版，等价于 make build-all）
# 使用方式：
#   pwsh ./build.ps1                       # 用 package.json 里的 version
#   pwsh ./build.ps1 -Version 1.0.6        # 手动指定版本号
# 要求：pwsh 7+、Go 1.21+、git
# =====================================================================

[CmdletBinding()]
param(
    [string]$Version
)

$ErrorActionPreference = 'Stop'

# ---- 1. 版本号：参数 > package.json > 兜底 ----
if (-not $Version) {
    if (Test-Path './package.json') {
        $Version = (Get-Content ./package.json -Raw | ConvertFrom-Json).version
    }
    if (-not $Version) { $Version = '0.0.0' }
}

# ---- 2. 收集 ldflags 注入信息 ----
$Commit = (git rev-parse --short HEAD 2>$null)
if (-not $Commit) { $Commit = 'none' }
$Date = (Get-Date).ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ssZ')
$LdFlags = "-s -w -X main.version=$Version -X main.commit=$Commit -X main.date=$Date"

Write-Host "VERSION=$Version  COMMIT=$Commit  DATE=$Date" -ForegroundColor Cyan
Write-Host ('=' * 60)

# ---- 3. 准备 build/ 目录 ----
New-Item -ItemType Directory -Force -Path build | Out-Null

# ---- 4. 备份原 GOOS/GOARCH，结束时还原 ----
$origGoos  = $env:GOOS
$origGoarch = $env:GOARCH

$targets = @(
    @{ OS = 'linux';   ARCH = 'amd64'; EXT = ''     },
    @{ OS = 'linux';   ARCH = 'arm64'; EXT = ''     },
    @{ OS = 'darwin';  ARCH = 'amd64'; EXT = ''     },
    @{ OS = 'darwin';  ARCH = 'arm64'; EXT = ''     },
    @{ OS = 'windows'; ARCH = 'amd64'; EXT = '.exe' },
    @{ OS = 'windows'; ARCH = 'arm64'; EXT = '.exe' }
)

try {
    foreach ($t in $targets) {
        $out = "build/acp-cli-$Version-$($t.OS)-$($t.ARCH)$($t.EXT)"
        Write-Host (">> Building {0}/{1,-5} -> {2}" -f $t.OS, $t.ARCH, $out) -ForegroundColor Yellow

        $env:GOOS   = $t.OS
        $env:GOARCH = $t.ARCH

        & go build -ldflags $LdFlags -o $out
        if ($LASTEXITCODE -ne 0) { throw "go build failed for $($t.OS)/$($t.ARCH)" }
    }
}
finally {
    # 还原环境变量（即便中途失败）
    $env:GOOS   = $origGoos
    $env:GOARCH = $origGoarch
}

# ---- 5. 列出产物 ----
Write-Host ('=' * 60)
Write-Host '=== ALL BUILDS DONE ===' -ForegroundColor Green
Get-ChildItem -Path build -File |
    Where-Object { $_.Name -like "acp-cli-$Version-*" } |
    Sort-Object Name |
    Format-Table @{L='Size'; E={'{0,8:N1} MB' -f ($_.Length / 1MB)}}, Name -AutoSize
