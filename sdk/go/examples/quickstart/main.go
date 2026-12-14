// Example: query a running POKD devnet.
//
//	go run ./sdk/go/examples/quickstart http://localhost:26657
package main

import (
	"context"
	"fmt"
	"os"

	pokd "github.com/pokd/pokd/sdk/go"
)

func main() {
	rpcURL := "http://localhost:26657"
	if len(os.Args) > 1 {
		rpcURL = os.Args[1]
	}
	client := pokd.NewClient(rpcURL)
	ctx := context.Background()

	status, err := client.Status(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, "status:", err)
		os.Exit(1)
	}
	fmt.Printf("chain: %s  height: %s  catching_up: %v\n",
		status.NodeInfo.Network, status.SyncInfo.LatestBlockHeight, status.SyncInfo.CatchingUp)

	validators, err := client.Validators(ctx, 0)
	if err != nil {
		fmt.Fprintln(os.Stderr, "validators:", err)
		os.Exit(1)
	}
	for _, v := range validators {
		fmt.Printf("validator %s power=%s name=%s\n", v.Address, v.VotingPower, v.Name)
	}
}
