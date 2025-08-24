module gopulse

go 1.24.4

require (
	g.smartech.ir/adverge-group/network/ad-servers/network-recommender-proto v0.5.2
)

replace g.smartech.ir/adverge-group/network/ad-servers/network-recommender-proto => ../network-recommender-proto

require (
	google.golang.org/protobuf v1.36.6 // indirect
)
