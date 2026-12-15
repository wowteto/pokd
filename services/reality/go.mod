module github.com/pokd/pokd/services/reality

go 1.26.5

require (
	github.com/lib/pq v1.12.3
	github.com/pokd/pokd/services/settlement-adapters v0.0.0
)

replace github.com/pokd/pokd/per => ../../per

replace github.com/pokd/pokd/services/settlement-adapters => ../settlement-adapters
