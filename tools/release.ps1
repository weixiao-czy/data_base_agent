#requires -Version 7.0
# Build exclusively from tracked source assets. Never zip the user's working dist folder.
$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest
Push-Location (Split-Path $PSScriptRoot -Parent)
try {
    go run -mod=readonly ./tools/build
    if ($LASTEXITCODE) { throw 'Windows build failed' }
    $desktop = Join-Path $PWD "output/LiteratureSearchAgent.exe"

    # Discover the actual schemas from the executable. This doubles as a protocol smoke test.
    $requests = @(
        '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"release","version":"1"}}}'
        '{"jsonrpc":"2.0","method":"notifications/initialized"}'
        '{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}'
    )
    $proc = [System.Diagnostics.Process]::new()
    $proc.StartInfo.FileName = $desktop
    $proc.StartInfo.ArgumentList.Add("--mcp")
    $proc.StartInfo.UseShellExecute = $false
    $proc.StartInfo.CreateNoWindow = $true
    $proc.StartInfo.RedirectStandardInput = $true
    $proc.StartInfo.RedirectStandardOutput = $true
    $proc.StartInfo.StandardOutputEncoding = [System.Text.Encoding]::UTF8
    $proc.StartInfo.StandardInputEncoding = [System.Text.UTF8Encoding]::new($false)
    $proc.Start() | Out-Null
    try {
        foreach ($line in $requests) {
            $proc.StandardInput.WriteLine($line)
            if ($line.Contains('notifications/')) { continue }
            $read = $proc.StandardOutput.ReadLineAsync()
            if (!$read.Wait(15000)) { throw 'MCP startup timed out' }
            $response = $read.Result | ConvertFrom-Json -AsHashtable
            if ($response.id -eq 1) { $version = $response.result.serverInfo.version }
            if ($response.ContainsKey('error')) { throw 'MCP initialization failed' }
        }
        $proc.StandardInput.Close()
        if (!$proc.WaitForExit(5000) -or $proc.ExitCode -ne 0) { throw 'MCP shutdown failed' }
    } finally {
        if (!$proc.HasExited) { $proc.Kill() }
        $proc.Dispose()
    }
    if ($env:RELEASE_TAG -and $env:RELEASE_TAG -ne "v$version") { throw "MCP version does not match the release tag" }
    $expected = @("clarify_topic", "plan_search", "search_papers", "build_literature_map", "citation_network", "compare_papers", "check_idea", "review_idea", "preview_counter", "counter_search")
    if (Compare-Object $expected @($response.result.tools.name)) { throw "Unexpected tools/list response" }
    Write-Host "Verified MCP $version with $($expected.Count) tools"
    Get-FileHash -Algorithm SHA256 -LiteralPath $desktop
} finally {
    Pop-Location
}
