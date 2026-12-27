#requires -Version 7.0
# Build exclusively from tracked source assets. Never zip the user's working dist folder.
$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest
Push-Location (Split-Path $PSScriptRoot -Parent)
try {
    go run -mod=readonly ./tools/build
    if ($LASTEXITCODE) { throw 'Windows build failed' }
    $name = 'LiteratureAgent-windows-x64'
    $dir = Join-Path $PWD "output/$name"
    $desktop = Join-Path $dir 'LiteratureSearchAgent.exe'
    $server = Join-Path $dir 'literature-mcp.exe'

    # Discover the actual schemas from the executable. This doubles as a protocol smoke test.
    $requests = @(
        '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"release","version":"1"}}}'
        '{"jsonrpc":"2.0","method":"notifications/initialized"}'
        '{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}'
    )
    $proc = [System.Diagnostics.Process]::new()
    $proc.StartInfo.FileName = $server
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
            if ($response.ContainsKey('error')) { throw 'MCP initialization failed' }
        }
        $proc.StandardInput.Close()
        if (!$proc.WaitForExit(5000) -or $proc.ExitCode -ne 0) { throw 'MCP shutdown failed' }
    } finally {
        if (!$proc.HasExited) { $proc.Kill() }
        $proc.Dispose()
    }
    if ($response.result.tools.Count -ne 6) { throw 'Unexpected tools/list response' }
    $response.result | ConvertTo-Json -Depth 64 | Set-Content -Encoding utf8NoBOM "$dir/tools.json"
    Copy-Item -LiteralPath 'docs/native.md' -Destination "$dir/README.md"
    Copy-Item -LiteralPath 'LICENSE' -Destination $dir
    Copy-Item -LiteralPath 'config/mcp.example.json' -Destination $dir

    $files = @($desktop, $server, "$dir/README.md", "$dir/LICENSE", "$dir/tools.json", "$dir/mcp.example.json")
    $files | ForEach-Object {
        $hash = (Get-FileHash -Algorithm SHA256 -LiteralPath $_).Hash.ToLowerInvariant()
        "$hash  $(Split-Path $_ -Leaf)"
    } | Set-Content -Encoding ascii "$dir/SHA256SUMS"
    $zip = "$dir.zip"
    Compress-Archive -LiteralPath ($files + "$dir/SHA256SUMS") -DestinationPath $zip -Force
    Get-FileHash -Algorithm SHA256 -LiteralPath $zip
} finally {
    Pop-Location
}
