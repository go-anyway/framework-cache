module github.com/go-anyway/framework-cache

go 1.25.4

require (
	github.com/go-anyway/framework-config v1.0.0
	github.com/patrickmn/go-cache v2.1.0+incompatible
)

replace (
	github.com/go-anyway/framework-config => ../core/config
)
