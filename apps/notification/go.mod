module github.com/doni-app/doni/apps/notification

go 1.27.5

replace (
	github.com/doni-app/doni/libs/contracts => ../../libs/contracts
	github.com/doni-app/doni/libs/service-kit-go => ../../libs/service-kit-go
)

require (
	github.com/doni-app/doni/libs/service-kit-go v0.0.0-00010101000000-000000000000
	github.com/stretchr/testify v1.12.1
)

require go.yaml.in/yaml/v3 v3.0.6 // indirect
