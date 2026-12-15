module github.com/toulminhq/tangoinfra/go

go 1.27.4

require (
	github.com/toulminhq/tangostd/go v0.0.0
	github.com/toulminhq/toulmin/go v0.10.1-0.20261214151855-84f7dc320058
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

replace github.com/toulminhq/toulmin/go => ../../toulmin/go

replace github.com/toulminhq/tangostd/go => ../../tangostd/go
