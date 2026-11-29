module github.com/skyfly200/mcp-gateway/proxy

go 1.23

require github.com/teslamotors/vehicle-command v0.4.1

require (
	github.com/cronokirby/saferith v0.33.0 // indirect
	github.com/golang-jwt/jwt/v5 v5.2.2 // indirect
	google.golang.org/protobuf v1.34.2 // indirect
)

// Same replace as Tesla's own go.mod (a BLE dependency; not used on Linux, but needed to resolve).
replace github.com/JuulLabs-OSS/cbgo => github.com/tinygo-org/cbgo v0.0.4
