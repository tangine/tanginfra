module github.com/tangine/tanginfra/go

go 1.27.5

require (
	github.com/tangine/tangstd/go v0.0.0-20261224033514-b94bc05213b1
	github.com/tangine/tangine/go v1.0.1-0.20261221173640-b81eca9f2422
	go.opentelemetry.io/otel v1.48.0
	go.opentelemetry.io/otel/trace v1.48.0
)

require (
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	go.opentelemetry.io/auto/sdk v1.2.2 // indirect
	go.opentelemetry.io/otel/log v1.48.0 // indirect
	go.opentelemetry.io/otel/metric v1.48.0 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
)

replace github.com/tangine/tangine/go => ../../tangine/go

replace github.com/tangine/tangstd/go => ../../tangstd/go
