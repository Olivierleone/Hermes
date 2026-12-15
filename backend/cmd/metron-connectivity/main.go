// Command metron-connectivity performs one explicit, authenticated, read-only
// Metron connectivity check. It is disabled unless administrator environment
// configuration opts in.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"hermes/internal/omnibus"
)

func main() {
	config := omnibus.LoadMetronConfig()
	provider, err := omnibus.NewMetronHashProvider(config)
	if err != nil {
		if errors.Is(err, omnibus.ErrMetronCredentials) {
			log.Fatal("Metron credentials are missing; set HERMES_METRON_API_TOKEN or the username/password variables")
		}
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := provider.TestConnectivity(ctx); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Metron connectivity verified (read-only)")
}
