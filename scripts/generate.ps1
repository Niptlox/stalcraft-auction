[Console]::OutputEncoding=$OutputEncoding=[Text.UTF8Encoding]::new($false)
$ErrorActionPreference = "Stop"
Set-Location (Join-Path $PSScriptRoot "..")
New-Item -ItemType Directory -Force internal/pb, internal/pb/swagger | Out-Null

protoc -I api `
    --go_out=internal/pb --go_opt=paths=source_relative `
    --go-grpc_out=internal/pb --go-grpc_opt=paths=source_relative `
    api/models/auction_model.proto api/auction_api/auction.proto
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

protoc -I api `
    --grpc-gateway_out=internal/pb --grpc-gateway_opt=paths=source_relative `
    --openapiv2_out=internal/pb/swagger `
    api/auction_api/auction.proto
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
