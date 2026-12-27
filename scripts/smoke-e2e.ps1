<#
.SYNOPSIS
  Functional E2E smoke test for Vaidya Nidhi covering healthz, OpenAPI docs,
  unauthenticated RBAC enforcement, public widget metadata, and Nginx security headers.
#>
param(
  [string]$WebBase = "http://localhost:8090",
  [string]$ApiBase = "http://localhost:8091"
)

$ErrorActionPreference = "Stop"
$failed = 0

function Check-Status($label, $url, $expected, $method = "GET") {
  $code = & curl.exe -s -o NUL -w "%{http_code}" -X $method $url
  if ($code -eq "$expected") {
    Write-Host "[PASS] $label -> HTTP $code" -ForegroundColor Green
  } else {
    Write-Host "[FAIL] $label -> got HTTP $code, want $expected" -ForegroundColor Red
    $script:failed++
  }
}

Check-Status "Frontend root" "$WebBase/" 200
Check-Status "Widget script" "$WebBase/widgets/vaidya-widget.js" 200
Check-Status "API healthz (basic)" "$ApiBase/api/healthz" 204
Check-Status "API healthz (details)" "$ApiBase/api/healthz?details=1" 200
Check-Status "OpenAPI Docs HTML" "$WebBase/api/docs" 200
Check-Status "OpenAPI YAML" "$WebBase/api/openapi.yaml" 200
Check-Status "Public hospital widget API" "$ApiBase/api/public/hospitals/endoworld" 200
Check-Status "Unauth /api/clinical/patients blocked" "$ApiBase/api/clinical/patients" 401
Check-Status "Unauth /api/tenants blocked" "$ApiBase/api/tenants" 401
Check-Status "Unauth /api/finance/tally.xml blocked" "$ApiBase/api/finance/tally.xml" 401

$headers = & curl.exe -sI "$WebBase/"
foreach ($h in @("Content-Security-Policy", "Permissions-Policy", "X-Content-Type-Options", "X-Frame-Options")) {
  if ($headers -match $h) {
    Write-Host "[PASS] Security header present: $h" -ForegroundColor Green
  } else {
    Write-Host "[FAIL] Missing security header: $h" -ForegroundColor Red
    $script:failed++
  }
}

if ($failed -gt 0) {
  Write-Host "`n$failed smoke check(s) FAILED." -ForegroundColor Red
  exit 1
}
Write-Host "`nAll Vaidya Nidhi smoke checks PASSED." -ForegroundColor Green
