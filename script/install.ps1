# 注意：本精简版云端构建仅发布 linux/amd64 预编译包，不提供 Windows 云端 Release 资产；本脚本仅供自行本地编译 Windows 二进制后参考使用。
# Download latest release from GitHub
if($PSVersionTable.PSVersion.Major -lt 5){
    Write-Host "Require PS >= 5,your PSVersion:"$PSVersionTable.PSVersion.Major -BackgroundColor DarkGreen -ForegroundColor White
    exit
}
$agentrepo = "Activity163/PeiQi-NeZha-Agent"
if ([System.Environment]::Is64BitOperatingSystem) {
    if ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") { $file = "nezha-agent_windows_arm64.zip" }
    else { $file = "nezha-agent_windows_amd64.zip" }
} else {
    $file = "nezha-agent_windows_386.zip"
}
$agentreleases = "https://api.github.com/repos/$agentrepo/releases"
if (Test-Path "C:\nezha\nezha-agent.exe") {
    Write-Host "Nezha monitoring already exists, delete and reinstall" -BackgroundColor DarkGreen -ForegroundColor White
    C:\nezha\nezha-agent.exe service uninstall
    Remove-Item "C:\nezha" -Recurse
}
Write-Host "Determining latest nezha release" -BackgroundColor DarkGreen -ForegroundColor White
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
$agenttag = (Invoke-WebRequest -Uri $agentreleases -UseBasicParsing | ConvertFrom-Json)[0].tag_name
if ([string]::IsNullOrWhiteSpace($agenttag)) {
    Write-Host "No release found in $agentrepo" -BackgroundColor DarkRed -ForegroundColor Green
    exit 1
}
$download = "https://github.com/$agentrepo/releases/download/$agenttag/$file"
Write-Host "Downloading: $download" -BackgroundColor DarkRed -ForegroundColor Green
Invoke-WebRequest $download -OutFile "C:\nezha.zip"
Expand-Archive "C:\nezha.zip" -DestinationPath "C:\temp" -Force
if (!(Test-Path "C:\nezha")) { New-Item -Path "C:\nezha" -type directory }
Move-Item -Path "C:\temp\nezha-agent.exe" -Destination "C:\nezha\nezha-agent.exe"
Remove-Item "C:\nezha.zip"
Remove-Item "C:\temp" -Recurse
C:\nezha\nezha-agent.exe service install
Write-Host "Enjoy It!" -BackgroundColor DarkGreen -ForegroundColor Red
