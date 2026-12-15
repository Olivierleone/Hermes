param(
    [string]$Python = "python",
    [string]$Environment = ".validation-node\rapidocr-v4c\venv"
)

$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$environmentPath = Join-Path (Get-Location) $Environment
$pythonVersion = & $Python -c "import sys; print(f'{sys.version_info.major}.{sys.version_info.minor}')"
if ($pythonVersion.Trim() -ne "3.11") {
    throw "RapidOCR validation requires Python 3.11; found $pythonVersion"
}
& $Python -m venv $environmentPath
$venvPython = Join-Path $environmentPath "Scripts\python.exe"
& $venvPython -m pip install --disable-pip-version-check --only-binary=:all: -r (Join-Path $root "requirements.lock")
& $venvPython -m pip check
Write-Host "Disposable RapidOCR environment ready at $environmentPath"
Write-Host "Worker: $root\worker.py"
